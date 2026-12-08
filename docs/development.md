# 开发指南

本文覆盖本地开发的日常命令、前端资源流水线、Ent 代码生成、检查与测试、CI 概览，以及改代码前需要知道的遗留问题。运行时部署见[部署指南](deployment.md)，表结构见[数据模型](data-model.md)。

- [环境要求](#环境要求)
- [快速上手](#快速上手)
- [Makefile 目标参考](#makefile-目标参考)
- [前端资源流水线](#前端资源流水线)
- [Ent 代码生成](#ent-代码生成)
- [代码检查与格式化](#代码检查与格式化)
- [测试](#测试)
- [常见改动路径](#常见改动路径)
- [CI 概览](#ci-概览)
- [已知遗留问题](#已知遗留问题)

## 环境要求

| 工具                                      | 版本要求                               | 用途           |
|-------------------------------------------|----------------------------------------|----------------|
| Go                                        | 1.27.3（`go.mod` 指定）                | 后端编译       |
| pnpm                                      | 12.x（`packageManager: pnpm@12.14.0`） | 前端依赖与构建 |
| golangci-lint                             | v2.x（配置为仓库根 `.golangci.yml`）   | 后端检查       |
| UPX                                       | 可选（检测不到自动跳过）               | 构建产物压缩   |
| markdownfmt / yamlfmt / shfmt / dockerfmt | 可选，仅 `make format` 需要            | 各类文件格式化 |

CI 统一使用预装工具链的镜像，本仓库不再自行构建 CI 镜像：GitHub Actions 各工作流用 `ghcr.io/dtapps/golang:latest`（`container.image` 引用），CNB 各流水线用 `docker.cnb.cool/dtapp/golang`（`docker.image` 引用）。本地不必复刻，缺什么装什么即可。

## 快速上手

```bash
make deps            # go mod tidy + download + pnpm install
make dev-backend     # DEBUG=true、SERVER_ADDR=0.0.0.0:9998、LOG_DB_ENABLE=true 启动
```

访问 http://localhost:9998 。首次启动自动创建 `data/ent.db`、`data/ent_log.db` 并建表。要看到数据，先在 `/account` 页面添加 iKuai / SmartDNS / AdGuard Home 账号；`TASK_RUN_IMMEDIATELY=true`（默认）会让任务启动即跑一轮。

改前端样式时另开终端跑 `make dev-frontend`（Tailwind watch，CSS 热更新不用重启后端）。

Makefile 会自动 `include .env` 并导出，所以 `make dev-backend` 能读到 `.env` 里的变量；直接 `go run cmd/backend/main.go` 则只用代码内置默认值（监听 8080）。

## Makefile 目标参考

| 目标                                | 作用                                                                                                                                     |
|-------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|
| `make` / `make setup`               | 等价 `make deps`                                                                                                                         |
| `make deps`                         | `go mod tidy` + `go mod download` + `pnpm install --frozen-lockfile`                                                                     |
| `make update-deps`                  | `go get -u ./...` + `pnpm update --latest`                                                                                               |
| `make dev-backend`                  | 带 DEBUG/LOG_DB_ENABLE 启动后端（9998）                                                                                                  |
| `make dev-frontend`                 | Tailwind watch + 同步 htmx/idiomorph 到 `cmd/backend/static`                                                                             |
| `make build-frontend`               | 构建前端资源到 `cmd/backend/static`                                                                                                      |
| `make goreleaser-release`           | 发布构建：GoReleaser 出 Linux amd64/arm64 的归档、deb/rpm/apk/pkg.tar.zst 与 `SHA256SUMS`，产物在 `dist/`（本地需显式 `VERSION=v1.2.3`） |
| `make goreleaser-snapshot`          | 快照构建，不创建 Release                                                                                                                 |
| `make goreleaser-check`             | 校验 `.goreleaser.yaml`                                                                                                                  |
| `make check-go`                     | `golangci-lint fmt` + `golangci-lint run`（build tags `goolm,stdjson`）                                                                  |
| `make check-node`                   | `pnpm install` + `audit` + `outdated` + `lint`（prettier check）+ `lint:unused`（knip）                                                  |
| `make lint-unused`                  | 单独跑 knip，列出「声明了但源码没引用」的依赖（规则见 `cmd/frontend/knip.json`）                                                         |
| `make deps-clean`                   | `knip --fix` 摘掉未使用依赖 → 重建 lockfile → `pnpm prune`                                                                               |
| `make check`                        | 后端 + 前端检查                                                                                                                          |
| `make cover-go`                     | Go 覆盖率 → `coverage.out`（CNB 门禁 / Codecov 共用口径）                                                                                |
| `make cover-go-cobertura`           | `coverage.out` → `coverage.xml`（Coveralls 用，Cobertura 保留完整路径）                                                                  |
| `make cover-node`                   | 前端覆盖率 → `cmd/frontend/coverage/lcov.info`                                                                                           |
| `make junit-go` / `make junit-node` | Codecov Test Analytics 的 JUnit 报告（依赖 gotestsum / vitest junit reporter）                                                           |
| `make format`                       | 依次格式化 Go / YAML / Markdown / Shell / Dockerfile                                                                                     |
| `make ent`                          | `ent new <Entity> --target ./internal/ent/schema`，只做 schema 脚手架，**不跑 codegen**（见下节）                                        |
| `make push` / `push-force`          | 推送当前分支到 origin 与 backup 双远端                                                                                                   |
| `make sync-*`                       | `scripts/sync-repo.sh` 的仓库镜像同步（origin=CNB 主仓库，backup=GitHub）                                                                |

**没有** `make test`、`make run`、`make docker`、`make release` 目标；覆盖率与 JUnit 命令统一在 Makefile「测试覆盖率」节，CI 只调 `make cover-*` / `make junit-*`（见下文）。

版本信息由 ldflags 注入 `internal/global`（`Version` / `GitCommit` / `BuildTime`），默认 `dev`；发布构建由 GoReleaser（`.goreleaser.yaml`）按 tag 注入，本地请显式传版本：`VERSION=v1.2.3 make goreleaser-release`。编译命令统一为 `CGO_ENABLED=0 go build -trimpath`（纯 Go SQLite，静态链接）。

## 前端资源流水线

前端“源码 → 内嵌产物”的链路：

```text
cmd/frontend/css/input.css
  → build.sh: tailwindcss -i ... -o ../backend/static/css/style.css --minify
  → build.sh: 拷贝 node_modules 里 htmx.org、idiomorph 的 dist 到 ../backend/static/libs/
  → cmd/backend/static/（已提交，//go:embed 内嵌进二进制）
```

- 没有打包器（无 vite/webpack），页面 JS 是 `cmd/backend/static/js` 下的原生脚本，由模板 `<script src>` 加载，不参与模块打包。
- `build.sh` 与 `dev.sh` 只差 Tailwind 的 `--watch --poll`。
- `cmd/backend/static/` 下的产物**不要手改**，改 `cmd/frontend` 源文件后重新构建。
- prettier 负责前端 HTML/JS/CSS 的 lint 与 format（根目录 `.prettierignore` 排除 `cmd/backend/static/`）。

### 未使用依赖检测（knip）

`make check-node` / `make lint-unused` 会跑 knip，列出「`package.json` 里声明了、但源码没有任何引用」的依赖；`make deps-clean` 用 `knip --fix` 把它们摘掉并重建 lockfile。

规则写在 `cmd/frontend/knip.json`，注意两点：

- **只查依赖层面**（`include` 只有 `dependencies`、`devDependencies`）。不开文件级检查——`cmd/backend/static/js` 的脚本由模板 `<script src>` 引入，knip 看不见模板里的引用，会把「只有模板引用、没有测试」的脚本误判成未使用。
- **静态分析看不见的引入方式写进 `ignoreDependencies`**：`htmx.org`、`idiomorph`（`build.sh` 从 `node_modules` 拷 dist）、`@tailwindcss/cli`（提供 `tailwindcss` 命令）、`@iconify-json/lucide`（`@egoist/tailwindcss-icons` 插件的图标数据源，插件在 CSS 里以 `@plugin` 注册）。新增这类依赖时要同步补进去，否则会被误报。

## Ent 代码生成

`internal/ent/` 与 `internal/ent_log/` 除 `schema/` 外全部是生成代码，**不要手工编辑**。改表结构的流程：

1. 修改 `internal/ent/schema/`（或 `internal/ent_log/schema/`）下对应实体文件。
2. 运行 `go run cmd/ent/main.go` 重新生成。
3. 启动时 `Schema.Create` 自动迁移（只增不删，不提供降级）。

`cmd/ent/main.go` 的两个关键点：

- **目标库靠改源码里的 `target` 变量切换**：当前值 `./internal/ent`，切到 `./internal/ent_log` 需要改代码（注释里有备选值），没有命令行参数。
- 启用的 Features：`NamedEdges`、`BidiEdgeRefs`、`Modifier`、`ExecQuery`、`Upsert`；并通过 `internal/ent/template/` 下 9 个自定义模板生成 `aggregate`、`order_by`、`pagination`、`to_map`、`query_gorm_compat`、`where_if` 等扩展文件。

`make ent` 目标只是 `ent new` 脚手架（新建 schema 文件），不是完整 codegen。

## 代码检查与格式化

统一入口是 `scripts/check.sh` 与 `scripts/format.sh`（`make check-*` / `make format` 是对它们的包装）：

- `scripts/check.sh [backend|frontend|all]`：后端按 `LINT_PLATFORMS`（默认当前平台）逐平台跑 `golangci-lint fmt` + `run --build-tags goolm,stdjson`；前端跑 `pnpm install` + `audit --production --audit-level high` + `outdated`（仅提示）+ `lint`。工具缺失直接报错，不自动安装。
- `scripts/format.sh [yaml|shell|markdown|docker|all]`：分别调用 `yamlfmt`（配置 `.yamlfmt`）、`markdownfmt`（全仓库 `*.md`）、`shfmt`（scripts/）、`dockerfmt`。
- `.golangci.yml`（v2 格式）：启用 errcheck、staticcheck、govet、ineffassign、misspell、bodyclose、contextcheck、gosec、unconvert，禁用 `unused`；排除 `cmd/ent`、`internal/ent`、`internal/ent_log`、`tests` 目录。

## 测试

```bash
# 后端
go test ./internal/...
make cover-go              # Go 覆盖率 → coverage.out

# 前端（Vitest + happy-dom）
pnpm --dir cmd/frontend test
make cover-node            # 前端覆盖率 → cmd/frontend/coverage/lcov.info

# CI 上报用（与 4 条覆盖率流水线同口径）
make cover-go-cobertura         # → coverage.xml（Coveralls）
make junit-go              # → go-test-report.xml（Codecov）
make junit-node            # → cmd/frontend/coverage/junit.xml（Codecov）
```

- 版本库内已提交的后端测试：`internal/handlers`、`internal/gin_middleware`、`internal/types`。
- **注意**：`.gitignore` 排除了 `internal/helper/**/*_test.go`——`internal/helper/{ikuai,smartdns,adguardhome}` 下存在本地测试文件，但**不进版本库**，换机器或 CI 上看不到它们。写 helper 测试前先了解这个口径。
- `tests/` 是打真实设备（如 `http://10.0.0.3/`）的手工集成测试，整个目录已 gitignore，CI 不执行。
- 前端测试位于 `cmd/frontend/test/*.test.ts`，被测对象是 `cmd/backend/static/js` 下的浏览器全局脚本；`vitest.config.mts` 把 root 上移到 `cmd/` 才能覆盖包外源码，`coverage.include` 显式列出源码目录（未被 import 的文件按 0% 计入分母；Vitest 5 已移除 `coverage.all`）。
- 覆盖率口径与 CI 上报细节见 [Go 测试覆盖率](coverage-go.md) 与 [前端测试覆盖率](coverage-node.md)。

## 常见改动路径

以下路径供参考，动手前对照现有实现：

- **新增/修改表字段**：改 `internal/ent/schema/*.go` → `go run cmd/ent/main.go` → 若有新数据源，在 `internal/core/sync_*.go` 加 `Record*` / `Sync*Item`（先写 `MonitorMetricRaw`，再 upsert 业务表）→ 累计类指标在 `CalcJob` 的 12 个 `Calc*All` 里补一个 `Calc*Item`（复用 `CalcDeltaFromRaw`，并在 `metric_type`/`sub_type` 枚举里加值）。
- **新增监控页面**：`internal/handlers/monitor-*.go` 加 handler → `internal/types/monitor-*.go` 加 Request/Response DTO → `internal/gin_server/router.go` 注册路由 → `cmd/backend/views/<页面>/index.html` 写模板（需要同时更新菜单 `components/menu.html`）。
- **新增上游设备客户端**：仿照 `internal/helper/<设备>/` 的结构（login + cookie 会话 + ttlcache/singleflight 复用）与 `internal/core/sync_<设备>.go` 的采集骨架。
- **调整定时任务**：注册在 `cmd/backend/main.go`（`3Minute` / `5Minute` / `15Minute`），统一带 `WithSingletonMode(LimitModeReschedule)`；间隔目前是硬编码常量。

## CI 概览

仓库是双远端结构：origin（CNB）为主平台，backup（GitHub）为备用，`scripts/sync-repo.sh` 维护同步。

### CNB（`.cnb.yml` + `.cnb/workflows/`）

| 流水线                            | 触发                              | 内容                                                                                                                                                                                                       |
|-----------------------------------|-----------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| push.yml                          | push                              | `make deps` + `make check`                                                                                                                                                                                 |
| push-coverage.yml                 | push                              | Go/Node 覆盖率上报（红线门禁当前已注释关闭）                                                                                                                                                               |
| pull-coverage.yml                 | PR                                | 同上 + 增量 diff 门禁（同样关闭）                                                                                                                                                                          |
| sca.yml                           | push / PR                         | 漏洞扫描 + License 扫描 + SBOM；PR 下 `failOnSeverity: high` 阻断                                                                                                                                          |
| release.yml                       | master：Web 按钮                  | `make goreleaser-release`（GoReleaser 一次构建 Linux amd64/arm64 的归档与系统包）→ 生成 changelog → 创建 Release（预发布按版本号后缀自动勾选）并上传产物与 `SHA256SUMS`                                    |
| build-image.yml                   | master：北京时间 00:00 / Web 按钮 | `make goreleaser-release`（配置只含 Linux amd64/arm64，镜像内二进制与 Release 一致，产物在 `dist/`）→ Docker 构建推 `${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`（正式版另推 `:latest`） |
| build-oci.yml                     | master：北京时间 00:00 / Web 按钮 | `make goreleaser-release` → 校验并筛选 Linux 产物 → ORAS 推 `${CNB_OCI_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`（正式版另推 `:latest`）                                                            |
| build-helm.yml                    | master：北京时间 00:00 / Web 按钮 | `helm lint` / `helm package charts/ikuai` → 推 `oci://${CNB_HELM_REGISTRY}/${CNB_GROUP_SLUG_LOWERCASE}`                                                                                                    |
| codewiki.yml                      | tag_push                          | 生成 Code Wiki                                                                                                                                                                                             |
| knowledge-base.yml                | push / issue                      | 用 `docs/**.md` 构建知识库                                                                                                                                                                                 |
| code-review.yml / cnb-sechook.yml | PR                                | AI 代码评审 / 敏感信息扫描                                                                                                                                                                                 |

`release.yml` 在 `master` 下挂两个事件：`crontab: 0 0 * * *`（每天北京时间 00:00，CNB 时区为 `Asia/Shanghai`）和 `web_trigger_release`（页面按钮手动触发，版本号由输入框给）。两者用 YAML 锚点 `.trigger_release` 复用同一份流水线；定时触发没有版本输入，脚本兜底成 `nightly`，预发布只认后缀、不传 `pre_release`。GitHub 不再通过 Open API 触发 CNB Release 或镜像流水线。

`build-image.yml` 挂两个事件：`crontab: 0 0 * * *`（每天北京时间 00:00，与 CNB Release 同一时刻）和 `web_trigger_build_docker_image`（页面按钮，挂在 `'**'` 下，所有分支可用）。两者用 YAML 锚点 `.trigger_build_image` 复用同一份流水线。注意 `'**'` 与 `master` 同时匹配 master 分支时，两条规则会并行执行——本文件里两个分支挂的是**不同**事件（按钮 / 定时），因此同一事件只会跑一份流水线。GitHub 侧的定时 nightly 镜像由 `schedule` 在每天 UTC 00:00 触发，与 GitHub Release 同一时刻，只推 GHCR，不触发 CNB。

`build-oci.yml` 与 `build-image.yml` 使用相同触发和版本规则，发布通用 OCI 制品，不是容器镜像。制品地址为 `${CNB_OCI_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`，内容为 Linux amd64/arm64 压缩包、Linux 系统包和 `SHA256SUMS`，可用 `oras pull oci.cnb.cool/dtapp/ikuai:v1.2.3` 拉取。

`build-helm.yml` 独立打包 `charts/ikuai` 并推送到同名 Helm 制品库，不依赖 GoReleaser；Chart 版本与发布版本一致，可用 `helm pull oci://helm.cnb.cool/dtapp/ikuai --version 1.2.3` 拉取。

CNB 是本仓库的主平台（origin），Release 一律**从源码构建**，不从 GitHub 搬产物：搬的话同一个 tag 会出现「两份产物」（CNB 构建的与 GitHub 搬来的，构建时间戳不同），谁后跑谁覆盖，行为不可预测。

### 版本号与预发布

版本号是按钮 / `workflow_dispatch` 的唯一输入，**预发布与否只看版本号后缀**，不接受人工勾选（布尔输入会和版本号打架）：

| 版本号                    | Release `prerelease`             | Docker / OCI `:latest` |
|---------------------------|----------------------------------|------------------------|
| `v1.2.3` / `1.2.3`        | 不勾选                           | 推送并覆盖             |
| `v1.2.3-rc.1`             | 勾选                             | 不推送                 |
| `v1.2.3-beta.1`           | 勾选                             | 不推送                 |
| `v1.2.3-alpha.1`          | 勾选                             | 不推送                 |
| `v1.2.3-nightly.20260101` | 勾选                             | 不推送                 |
| `nightly`                 | 勾选（自动展开成带日期的版本号） | 不推送                 |

`nightly` 不是版本号，是 **CNB / GitHub 定时任务的默认值**（手动填也行）：自动展开成 `<最近正式版 + 1 个补丁>-nightly.<UTC 构建日期>`，例如最近正式版 `v1.0.43` → tag `v1.0.44-nightly.20261116`。CNB 每天北京时间 00:00 触发，GitHub 每天 UTC 00:00 触发；每边每天一个 tag，发布后各平台只保留最近 3 个 nightly Release。

⚠️ 基版本只认**严格的三段式**版本 tag：历史上存在 `v1.0.44.rc1` 这种「点分隔」的预发布 tag，它不能被当成最近正式版，否则基版本推导会直接失败。备用远端（如 GitHub）可能一个正式版 tag 都没同步过，这时改取最大的预发布基版本（如 `v1.0.44-rc.3` → `1.0.44`）直接使用、不再 +1，避免推出 `v0.0.1-nightly.*` 这种版本号。

GitHub Release 的判定、归一化与 Tag 校验使用 `dtapps/release-version-action@main`，`nightly_fallback` 设为 `prerelease_or_zero`，与下述回退语义一致。CNB 的 `.cnb/workflows/release.yml`、`.cnb/workflows/build-image.yml`、`.cnb/workflows/build-oci.yml` 与 `.cnb/workflows/build-helm.yml` 使用 `docker.cnb.cool/dtapp/plugins/release-version:latest`，GitHub 的 `release.yml`、`build-image.yml`、`build-oci.yml` 与 `build-helm.yml` 使用同系列 Action。

更新内容的「同渠道对比」另有一份实现：`scripts/ci/release-changelog.sh`。它含渠道判定与 tag 白名单正则（现有渠道 rc / beta / alpha / nightly 均已覆盖，nightly 允许 `-nightly`、`-nightly.20260101`、`-nightly.20260101.1` 三种写法）；新增预发布渠道时必须同步改 Action、`resolve-prerelease.sh` 与 changelog 脚本，否则该渠道的 tag 进不了候选集，changelog 会退化成「首次发布」或错比到稳定版。基准逐级回退：同渠道 → 上一个正式版 → 任意其它合法版本 tag（只同步了 rc tag 的备用远端靠这一级出正文）；只有仓库里连一个合法版本 tag 都没有时才中断发布。

CNB 的 `git:release` 用 `optionsFrom: ./.cnb-release-options.json` 读取 `tag` / `title` / `descriptionFromFile` / `preRelease`：该 JSON 由前一个 stage 按版本号生成（已 gitignore）。不走 `options: preRelease: ${...}` 插值，是因为 `preRelease` 的类型是严格的 `Boolean`，而变量替换产出字符串 `"false"`，字符串在布尔位置上容易被当成真值，正式版会被误勾成预发布。

### Release 正文

正文（发布说明）同样只有一份实现：`scripts/ci/render-release-body.sh`，CNB 与 GitHub 两条发布流水线都调用它，避免两边各写一遍表格、标题和下载链接，改一处忘一处。下载表的「说明」列由它 source 的 `scripts/ci/describe-artifact.sh` 统一提供；文案集中在后者的 `DESC_*` 变量，流水线可在调用前 export 同名变量覆盖，无需改脚本。

它按环境变量接收参数：`VERSION`、`PRERELEASE`、`DL_BASE`（附件下载基址）、`STABLE_URL`（正式版列表页）、`ARTIFACT_DIR`（默认 `bin`）、`OUT_FILE`（默认 `release_body.md`）、`CHANGELOG`；脚本另支持可选 `COMMIT_SHA` + `REPO_URL`（有则加提交链接），当前工作流不传。生成的正文结构：

| 区块       | 内容                                                                    |
|------------|-------------------------------------------------------------------------|
| 预发布警示 | 仅 `PRERELEASE=true` 时出现在最顶部，附「最新正式版」链接               |
| 发布信息   | 版本号、发布类型（正式 / 预发布）、构建时间                             |
| 下载       | 平台 / 架构 / 文件名（带下载链接）/ 大小 / 说明，从产物目录实际扫描生成 |
| 校验       | 有 `SHA256SUMS` 才写，避免正文承诺一个不存在的文件                      |
| 更新内容   | `CHANGELOG`；为空时兜底成「暂无更新内容。」                             |

产物目录为空时输出提示而不是空表格，CNB 侧还会在打包无产物时直接失败，避免发出零附件的 Release。

```bash
# 改了 CNB / GitHub 镜像脚本的正则先跑自检
bash scripts/ci/resolve-prerelease.sh --self-test

# 改了正文格式先跑自检（假产物 + 正式版/预发布/空目录三种场景）
bash scripts/ci/render-release-body.sh --self-test

# 改了附件说明文案先跑自检（解析 / 文案 / 覆盖三类用例）
bash scripts/ci/describe-artifact.sh --self-test
```

### GitHub（`.github/workflows/`，备用远端）

`release.yml` 用根目录 `.goreleaser.yaml` 一次产出 Linux amd64/arm64 的归档与 deb/rpm/apk/pkg.tar.zst：四个系统包由同一条 GoReleaser nfpms 生成（文件名差异在 `overrides`，包内版本由 nfpm 把预发布段转成 `~` 形式），`SHA256SUMS` 由 checksum 阶段原生覆盖全部产物，随后用 `softprops/action-gh-release` 创建 Release；不产出 Windows / macOS / AppImage / fpk 产物。触发方式为手动填版本号。版本命名口径见 `.goreleaser.yaml` 头部注释。

`build-image.yml` 现在也能跑通：它引用 `.github/docker/Dockerfile.backend`，该文件与 `.cnb/docker/Dockerfile.backend` 一一对应（只差基础镜像 `ghcr.io/dtapps/alpine` 与 `docker.cnb.cool/dtapp/alpine`）。触发方式有两种：手动填版本号，或**每天 UTC 00:00 定时**（`schedule`，与 `release.yml` 同一时刻，版本号固定 `nightly`）。镜像只推 GHCR，不触发 CNB，最后推 ServerChan3 通知。

`build-oci.yml` 独立发布通用 OCI 制品：版本门禁通过后执行 `make goreleaser-release`，只筛选 Linux amd64/arm64 压缩包、Linux 系统包并重新生成 `SHA256SUMS`，再由 ORAS 推到 `ghcr.io/<owner>/<repo>/artifacts/ikuai`。正式版同时推 `:latest`，预发布只推版本号标签；它不包含容器镜像 manifest，也不会触发 CNB。

`build-helm.yml` 独立打包 `charts/ikuai`：把 Chart 复制到临时目录，将 `image.repository` 替换为当前仓库的 GHCR 镜像地址，再用 `helm package --version <版本号去 v> --app-version <完整 tag>` 动态覆盖 Chart 元数据，最后推到 `oci://ghcr.io/<owner>/<repo>/charts`，最终 Chart 地址为 `oci://ghcr.io/<owner>/<repo>/charts/ikuai`。仓库内 `charts/ikuai` 的默认镜像地址仍保留为 CNB，GitHub 打包不会改写源码。

⚠️ 定时 nightly 镜像每天多一个版本号标签（`v0.0.44-nightly.20261117` 这种），GHCR 侧的标签只增不删（刻意保留，避免仍在用旧版本的用户拉不到镜像）；配额真不够时按 `actions/delete-package-versions` 只清理 untagged 版本。

覆盖率目标（`cover-go` / `cover-go-cobertura` / `cover-node` / `junit-go` / `junit-node`）已统一定义在 Makefile「测试覆盖率」节，CNB 与 GitHub 的 4 条覆盖率流水线共用；检查目标是 `make check`（后端 + 前端），CNB / GitHub 的 `push.yml` 都调用它。其余部分：各工作流统一引用的 `ghcr.io/dtapps/golang:latest` / `docker.cnb.cool/dtapp/golang` 基础镜像与 `codecov.yml` 配置（flags go/node，状态 informational）。

### 发版流程与平台同步

**CNB 与 GitHub 各自发版，互不搬运产物**：

- **CNB（主平台）**：`.cnb/workflows/release.yml`，从源码构建 → 发 CNB Release。`master` 下提供页面按钮（`web_trigger_release`）与每天北京时间 00:00 的定时任务（`crontab: 0 0 * * *`），共用同一份流水线。
- **GitHub（备用远端）**：`.github/workflows/release.yml`，**手动填版本号**或**每天 UTC 00:00 定时**（`schedule` 触发时版本号固定为 `nightly`，由 `dtapps/release-version-action@main` 展开成带日期的版本号）。两边独立构建、独立发布，不通过 API 互相触发 Release。

GitHub 的流程：`version`（宿主机运行 Action，解析版本并校验 Tag）→ `prepare`（生成构建与发布参数）→ `build`（GoReleaser Linux 双架构构建，产物 `dist/`）→ `release`（发 GitHub Release，并清理旧 nightly）→ `announce`（非 nightly 发布公告）→ `notify`（ServerChan3 推送通知）。

镜像侧（`build-image.yml`）的流程：`binaries`（`make goreleaser-release`，从 `dist/` 取 linux/amd64 + linux/arm64 裸二进制）→ `image`（buildx 合成多架构 manifest 并推 GHCR）→ `notify`（ServerChan3 推送通知，附镜像标签）。CNB 镜像由自己的定时或页面按钮流水线独立构建，不由 GitHub 触发。

OCI 制品侧（`build-oci.yml`）的流程：`version-gate` → `build`（GoReleaser 构建并整理 Linux 制品）→ `publish`（ORAS 推 GHCR）。Helm 侧（`build-helm.yml`）的流程：`version-gate` → `publish`（临时 Chart 覆盖版本与镜像仓库，lint / package / registry login / push）。两条流水线互不依赖，也不依赖 Release 或镜像工作流的产物。

发布二进制由根目录 `.goreleaser.yaml` 统一构建：Linux amd64/arm64 → 归档 + deb/rpm/apk/pkg.tar.zst → `SHA256SUMS`，产物都在 `dist/`。`dist/` 里还有 metadata 与构建目录，所以上传与正文渲染只认 `.tar.gz` / `.deb` / `.rpm` / `.apk` / `.pkg.tar.zst` / `SHA256SUMS`，不会把它们当附件。Release 的创建与正文仍由各平台流水线负责（`release.disable: true`），更新内容仍由 `scripts/ci/release-changelog.sh` 生成。

### 凭据与 nightly 清理

**需要配置的凭据**（未配置则对应平台静默跳过，不影响发版）：

| Secret               | 用在哪 | 说明                                                |
|----------------------|--------|-----------------------------------------------------|
| `SERVERCHAN_SENDKEY` | 通知   | ServerChan3 推送 key（`SCTxxx` 或 `sctp{uid}t...`） |

仓库不再包含 Gitee 的 `.workflow` 发布工作流或独立发布脚本，CNB 与 GitHub 也不会触发 Gitee 发布。

⚠️ **CNB 与 GitHub 的 nightly 清理各自独立**：一边删除旧 nightly 不会传播到另一边，两边都只保留最近 3 个。CNB 在日期 nightly 发布后调用 `docker.cnb.cool/dtapp/plugins/release-cleaner:latest`（`by_count` + `keep: 3`，同时删除 Git Tag），并用 `protect` 保护正式版、rc / beta / alpha 与旧式点分隔预发布；GitHub 仍由 `scripts/ci/delete-release.sh` 清理。清理失败不阻断已经完成的 Release。

### 提交来源

GitHub 与 CNB 的发布、镜像构建工作流均不提供 `commit` 输入，统一以本次触发提交（`github.sha` / 当前分支 HEAD）为准；要构建或发布特定提交，应到对应分支或提交页面触发。Release 正文、公告和通知不再展示 Git 提交，镜像也不再注入提交构建信息。

## 已知遗留问题

改到相关区域时注意，避免误判：

1. **`internal/gin_server/server.go` 的注释错位**：约 81/84 行两处注释写反了（写“Gzip 压缩”处实际挂的是 CORS，写“CORS”处实际是 Gzip），真实顺序以代码为准。
2. **`cmd/backend/Taskfile.yml`** 是早期 Wails3 桌面项目的遗留文件，与当前 Gin 服务无关；根目录 `Taskfile.yml` 只提供 dev 快捷方式。
3. **`.github/docker/Dockerfile.backend`（及 CNB 侧 `.cnb/docker/Dockerfile.backend`）** 的 ARG/ENV 里有 `HTTP_PORT`、`DEVICE_CODE`、`DEVICE_NAME`，但 `internal/helper/sys_env/env.go` 并不读取这些变量，属遗留。
4. **`internal/initialize/ent.go` 末尾**的 `MigrateOldData` 及 `main.go` 对应调用已整体注释，旧数据迁移是死代码。
5. **`internal/manager/mixed_manager`** 的 gRPC 分流分支为空，启动日志里的 “MCP + gRPC” 是预留骨架，当前没有这两类服务。
6. **优雅关闭**（`cmd/backend/main.go`）：`mixedMgr.Stop(ctx)` 用 `go` 派发且无 Wait，进行中的请求不保证在 30s 窗口内排空；关闭路径重新 `NewManager` 的写法因 `sync.Once` 单例实际返回启动实例。
7. `handlers/common.go` 里的 `renderHTML*` 系列与 `TriggerHTMX`、`BindJSONWithDefaults` 等是已定义但暂无调用方的预留设施。
