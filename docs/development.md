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

| 目标                                 | 作用                                                                                                |
|--------------------------------------|-----------------------------------------------------------------------------------------------------|
| `make` / `make setup`                | 等价 `make deps`                                                                                    |
| `make deps`                          | `go mod tidy` + `go mod download` + `pnpm install --frozen-lockfile`                                |
| `make update-deps`                   | `go get -u ./...` + `pnpm update --latest`                                                          |
| `make dev-backend`                   | 带 DEBUG/LOG_DB_ENABLE 启动后端（9998）                                                             |
| `make dev-frontend`                  | Tailwind watch + 同步 htmx/idiomorph 到 `cmd/backend/static`                                        |
| `make build-frontend`                | 构建前端资源到 `cmd/backend/static`                                                                 |
| `make build-all`                     | clean 后交叉编译 6 个平台（linux/windows/darwin × amd64/arm64），产物 `bin/ikuai-<os>-<arch>[.exe]` |
| `make build-linux-amd64` 等          | 单平台构建                                                                                          |
| `make clean` / `make clean-binaries` | 清理构建目录 / 删除压缩产物对应的裸二进制                                                           |
| `make check-go`                      | `golangci-lint fmt` + `golangci-lint run`（build tags `goolm,stdjson`）                             |
| `make check-node`                    | `pnpm install` + `audit` + `outdated` + `lint`（prettier check）+ `lint:unused`（knip）             |
| `make lint-unused`                   | 单独跑 knip，列出「声明了但源码没引用」的依赖（规则见 `cmd/frontend/knip.json`）                    |
| `make deps-clean`                    | `knip --fix` 摘掉未使用依赖 → 重建 lockfile → `pnpm prune`                                          |
| `make check`                         | 后端 + 前端检查                                                                                     |
| `make cover-go`                      | Go 覆盖率 → `coverage.out`（CNB 门禁 / Codecov 共用口径）                                           |
| `make cover-go-cobertura`            | `coverage.out` → `coverage.xml`（Coveralls 用，Cobertura 保留完整路径）                             |
| `make cover-node`                    | 前端覆盖率 → `cmd/frontend/coverage/lcov.info`                                                      |
| `make junit-go` / `make junit-node`  | Codecov Test Analytics 的 JUnit 报告（依赖 gotestsum / vitest junit reporter）                      |
| `make format`                        | 依次格式化 Go / YAML / Markdown / Shell / Dockerfile                                                |
| `make ent`                           | `ent new <Entity> --target ./internal/ent/schema`，只做 schema 脚手架，**不跑 codegen**（见下节）   |
| `make push` / `push-force`           | 推送当前分支到 origin 与 backup 双远端                                                              |
| `make sync-*`                        | `scripts/sync-repo.sh` 的仓库镜像同步（origin=CNB 主仓库，backup=GitHub）                           |

**没有** `make test`、`make run`、`make docker`、`make release` 目标；覆盖率与 JUnit 命令统一在 Makefile「测试覆盖率」节，CI 只调 `make cover-*` / `make junit-*`（见下文）。

版本信息由 ldflags 注入 `internal/global`（`Version` / `GitCommit` / `BuildTime`），默认 `dev`；正式构建时 `VERSION=... make build-all` 传入。构建命令统一为 `CGO_ENABLED=0 go build -trimpath`（纯 Go SQLite，静态链接）。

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

| 流水线                            | 触发                        | 内容                                                                                                                                 |
|-----------------------------------|-----------------------------|--------------------------------------------------------------------------------------------------------------------------------------|
| push.yml                          | push                        | `make deps` + `make check`                                                                                                           |
| push-coverage.yml                 | push                        | Go/Node 覆盖率上报（红线门禁当前已注释关闭）                                                                                         |
| pull-coverage.yml                 | PR                          | 同上 + 增量 diff 门禁（同样关闭）                                                                                                    |
| sca.yml                           | push / PR                   | 漏洞扫描 + License 扫描 + SBOM；PR 下 `failOnSeverity: high` 阻断                                                                    |
| release.yml                       | master：Web 按钮 / API 触发 | `make build-all` → SHA256SUMS → 生成 changelog → 渲染正文 → 创建 Release（预发布按版本号后缀自动勾选）并上传 `bin/*`                 |
| build-image.yml                   | Web 按钮 / API 触发         | 构建前端与 linux-amd64 二进制 → Docker 构建推 `${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`（正式版另推 `:latest`） |
| codewiki.yml                      | tag_push                    | 生成 Code Wiki                                                                                                                       |
| knowledge-base.yml                | push / issue                | 用 `docs/**.md` 构建知识库                                                                                                           |
| code-review.yml / cnb-sechook.yml | PR                          | AI 代码评审 / 敏感信息扫描                                                                                                           |

`release.yml` 在 `master` 下挂两个事件：`web_trigger_release`（页面按钮手动触发，版本号由输入框给）和 `api_trigger_release`（由 GitHub Actions 在 Release 发布成功后调用 CNB Open API 触发，`event=api_trigger_release`，版本号从 `env.version` 传）。两者用 YAML 锚点 `.trigger_release` 复用同一份流水线；版本号留空都兜底成 `nightly`，预发布只认后缀、不传 `pre_release`。定时 nightly 统一由 GitHub Actions 的 `schedule` 触发，CNB 不再配置 `crontab`，避免两边同时发同一天的 tag。

`build-image.yml` 同样挂两个事件：`web_trigger_build_docker_image`（页面按钮，挂在 `'**'` 下，所有分支可用）和 `api_trigger_build_docker_image`（Open API，挂在 `master` 下，由 GitHub Actions 在 GHCR 镜像推送成功后触发，`event=api_trigger_build_docker_image`，版本号从 `env.version` 传）。两者用 YAML 锚点 `.trigger_build_image` 复用同一份流水线。注意 `'**'` 与 `master` 同时匹配 master 分支时，两条规则会并行执行——本文件里两个分支挂的是**不同**事件（按钮 vs API），因此同一事件只会跑一份流水线。定时 nightly 镜像同样只由 GitHub Actions 的 `schedule` 触发，CNB 不配 `crontab`。

CNB 是本仓库的主平台（origin），Release 一律**从源码构建**，不从 GitHub 搬产物：搬的话同一个 tag 会出现「两份产物」（CNB 构建的与 GitHub 搬来的，构建时间戳不同），谁后跑谁覆盖，行为不可预测。

### 版本号与预发布

版本号是按钮 / `workflow_dispatch` 的唯一输入，**预发布与否只看版本号后缀**，不接受人工勾选（布尔输入会和版本号打架）：

| 版本号                    | Release `prerelease`             | Docker `:latest` |
|---------------------------|----------------------------------|------------------|
| `v1.2.3` / `1.2.3`        | 不勾选                           | 推送并覆盖       |
| `v1.2.3-rc.1`             | 勾选                             | 不推送           |
| `v1.2.3-beta.1`           | 勾选                             | 不推送           |
| `v1.2.3-alpha.1`          | 勾选                             | 不推送           |
| `v1.2.3-nightly.20260101` | 勾选                             | 不推送           |
| `nightly`                 | 勾选（自动展开成带日期的版本号） | 不推送           |

`nightly` 不是版本号，是 **GitHub Actions 定时任务的默认值**（手动填也行）：自动展开成 `<最近正式版 + 1 个补丁>-nightly.<UTC 构建日期>`，例如最近正式版 `v1.0.43` → tag `v1.0.44-nightly.20261116`。每天一个 tag，发布后各平台只保留最近 3 个 nightly Release。

⚠️ 基版本只认**严格的三段式**版本 tag：历史上存在 `v1.0.44.rc1` 这种「点分隔」的预发布 tag，它不能被当成最近正式版，否则基版本推导会直接失败。备用远端（如 GitHub）可能一个正式版 tag 都没同步过，这时改取最大的预发布基版本（如 `v1.0.44-rc.3` → `1.0.44`）直接使用、不再 +1，避免推出 `v0.0.1-nightly.*` 这种版本号。

判定与归一化只有一份实现：`scripts/ci/resolve-prerelease.sh`（导出 `TAG` / `PRERELEASE` / `VERSION_TYPE` / `CHANNEL` / `VERSION_BARE` / `PRE_NOTE`）。CNB 的 `.cnb/workflows/release.yml`、`.cnb/workflows/build-image.yml` 与 GitHub 的两条流水线都 `source` 它，改规则只改这一处。注意该脚本必须保持 POSIX sh 语法——CNB 的 stage 默认用 `sh`（dash）执行，GitHub 用 bash。

更新内容的「同渠道对比」另有一份实现：`scripts/ci/release-changelog.sh`。它含渠道判定与 tag 白名单正则（现有渠道 rc / beta / alpha / nightly 均已覆盖，nightly 允许 `-nightly`、`-nightly.20260101`、`-nightly.20260101.1` 三种写法）；新增预发布渠道时必须同步改这两处，否则该渠道的 tag 进不了候选集，changelog 会退化成「首次发布」或错比到稳定版。基准逐级回退：同渠道 → 上一个正式版 → 任意其它合法版本 tag（只同步了 rc tag 的备用远端靠这一级出正文）；只有仓库里连一个合法版本 tag 都没有时才中断发布。

CNB 的 `git:release` 用 `optionsFrom: ./.cnb-release-options.json` 读取 `tag` / `title` / `descriptionFromFile` / `preRelease`：该 JSON 由前一个 stage 按版本号生成（已 gitignore）。不走 `options: preRelease: ${...}` 插值，是因为 `preRelease` 的类型是严格的 `Boolean`，而变量替换产出字符串 `"false"`，字符串在布尔位置上容易被当成真值，正式版会被误勾成预发布。

### Release 正文

正文（发布说明）同样只有一份实现：`scripts/ci/render-release-body.sh`，CNB 与 GitHub 两条发布流水线都调用它，避免两边各写一遍表格、标题和下载链接，改一处忘一处。下载表的「说明」列由它 source 的 `scripts/ci/describe-artifact.sh` 统一提供；文案集中在后者的 `DESC_*` 变量，流水线可在调用前 export 同名变量覆盖，无需改脚本。

它按环境变量接收参数：`VERSION`、`PRERELEASE`、`DL_BASE`（附件下载基址）、`STABLE_URL`（正式版列表页）、`ARTIFACT_DIR`（默认 `bin`）、`OUT_FILE`（默认 `release_body.md`）、`CHANGELOG`，可选 `COMMIT_SHA` + `REPO_URL`（有则加提交链接）。生成的正文结构：

| 区块       | 内容                                                                    |
|------------|-------------------------------------------------------------------------|
| 预发布警示 | 仅 `PRERELEASE=true` 时出现在最顶部，附「最新正式版」链接               |
| 发布信息   | 版本号、发布类型（正式 / 预发布）、提交、构建时间                       |
| 下载       | 平台 / 架构 / 文件名（带下载链接）/ 大小 / 说明，从产物目录实际扫描生成 |
| 校验       | 有 `SHA256SUMS` 才写，避免正文承诺一个不存在的文件                      |
| 更新内容   | `CHANGELOG`；为空时兜底成「暂无更新内容。」                             |

产物目录为空时输出提示而不是空表格，CNB 侧还会在打包无产物时直接失败，避免发出零附件的 Release。

```bash
# 改了正则先跑自检
bash scripts/ci/resolve-prerelease.sh --self-test

# 改了正文格式先跑自检（假产物 + 正式版/预发布/空目录三种场景）
bash scripts/ci/render-release-body.sh --self-test

# 改了附件说明文案先跑自检（解析 / 文案 / 覆盖三类用例）
bash scripts/ci/describe-artifact.sh --self-test
```

### GitHub（`.github/workflows/`，备用远端）

`release.yml` 已按本仓库的产物名（`ikuai-*`）与 Makefile（`make build-all`）对齐，可以正常发版。

`build-image.yml` 现在也能跑通：它引用 `.github/docker/Dockerfile.backend`，该文件与 `.cnb/docker/Dockerfile.backend` 一一对应（只差基础镜像 `ghcr.io/dtapps/alpine` 与 `docker.cnb.cool/dtapp/alpine`）。触发方式有两种：手动填版本号，或**每天 UTC 00:00 定时**（`schedule`，与 `release.yml` 同一时刻，版本号固定 `nightly`）。镜像推送成功后触发 CNB 的 `api_trigger_build_docker_image` 同步 CNB 镜像仓库，并触发 GitLab 的镜像同步 job（复制到 GitLab 自带 Registry），最后推 ServerChan3 通知。

⚠️ 定时 nightly 镜像每天多一个版本号标签（`v0.0.44-nightly.20261117` 这种），GHCR 侧的标签只增不删（刻意保留，避免仍在用旧版本的用户拉不到镜像）；配额真不够时按 `actions/delete-package-versions` 只清理 untagged 版本。

覆盖率目标（`cover-go` / `cover-go-cobertura` / `cover-node` / `junit-go` / `junit-node`）已统一定义在 Makefile「测试覆盖率」节，CNB 与 GitHub 的 4 条覆盖率流水线共用；检查目标是 `make check`（后端 + 前端），CNB / GitHub 的 `push.yml` 都调用它。其余部分：各工作流统一引用的 `ghcr.io/dtapps/golang:latest` / `docker.cnb.cool/dtapp/golang` 基础镜像与 `codecov.yml` 配置（flags go/node，状态 informational）。

### 发版流程与多平台同步

**两个平台各自发版，互不搬运产物**：

- **CNB（主平台）**：`.cnb/workflows/release.yml`，从源码构建 → 发 CNB Release。`master` 下提供页面按钮（`web_trigger_release`）与 Open API（`api_trigger_release`）两种触发，共用同一份流水线，不再有定时 nightly。
- **GitHub（备用远端）**：`.github/workflows/release.yml`，**手动填版本号**或**每天 UTC 00:00 定时**（`schedule` 触发时版本号固定为 `nightly`，由 `resolve-prerelease.sh` 展开成带日期的版本号）。定时 nightly 统一在这里触发；发完 GitHub Release 后，通过 CNB Open API 触发 `api_trigger_release`（只传 `version`），再把 Release 镜像到 Gitee / GitLab / GitCode 三个平台，最后推 ServerChan3 通知。

GitHub 的流程：`prepare`（解析版本号）→ `build`（六平台交叉编译）→ `release`（发 GitHub Release，并清理旧 nightly）→ `sync-gitee` / `sync-gitlab` / `sync-gitcode` → `notify`（ServerChan3 推送通知，附各平台同步状态）。

镜像侧（`build-image.yml`）的流程：`binaries`（编 linux/amd64 + linux/arm64 二进制）→ `image`（buildx 合成多架构 manifest 并推 GHCR）→ `sync-cnb`（触发 CNB 的 `api_trigger_build_docker_image`，由 CNB 从源码再构建一份推到 CNB 镜像仓库）→ `sync-gitlab`（触发 GitLab 的 `build-image` job，用 skopeo 把多架构 manifest 复制进 GitLab 自带的 Container Registry）→ `notify`（ServerChan3 推送通知，附镜像标签与各平台同步状态）。Gitee / GitCode 的镜像同步暂未接入（Gitee 社区版没有托管镜像仓库，`build@docker` 插件也不支持多架构）。

镜像同步两种口径**不一样**，别混：

| 平台   | 做法                                          | 原因                                                                        |
|--------|-----------------------------------------------|-----------------------------------------------------------------------------|
| CNB    | 从源码**重新构建**一份推到 `docker.cnb.cool`  | 与 Release 同口径：CNB 是主平台，产物与提交天然一致                         |
| GitLab | 用 `skopeo copy --all` **复制** manifest list | gitlab.com 共享 runner 不是特权容器，不能 docker build；kaniko 只支持单架构 |

⚠️ GitLab 侧的「复制」不是 Release 那种产物搬运：搬产物会让同一个 tag 出现两份互相覆盖的产物，镜像复制不会（同一个镜像放进两个 registry，digest 可校验）。`--preserve-digests` 优先保留源仓库的 digest，目标仓库不支持同一种 manifest 格式时自动退回普通复制（内容等价，digest 可能变化）。镜像同步的源是 **GHCR**（GitHub 刚推上去的那份），通过 `variables[IMAGE_SOURCE]` 传给 GitLab 侧。

⚠️ **GitLab 侧必须带 `--all`**：本项目镜像是 amd64 + arm64 多架构，不带 `--all` 只会搬过去一个架构（IPVibe 是单架构，那边不需要）。

GitLab 侧的两个 job 用 `IMAGE_SYNC=1` 互斥：镜像流水线的触发带 `variables[IMAGE_SYNC]=1`，release job 的 rules 要求 `IMAGE_SYNC != "1"`，所以镜像那次触发不会顺带发一遍 Release（镜像同步时 GitHub Release 可能还没发布，release job 会因取不到附件而失败）。

GitLab 侧的镜像仓库认证按优先级取：`CI_REGISTRY_USER` + `CI_REGISTRY_PASSWORD`（项目配 Registry Deploy Token 后 GitLab 自动注入）→ `GL_REGISTRY_USER` + `GL_REGISTRY_TOKEN`（自定义 PAT，需 `write_registry`）→ `CI_JOB_TOKEN` + 用户名 `gitlab-ci-token`（兜底，需项目允许 job token 推镜像）。目标地址用 GitLab 自动注入的 `CI_REGISTRY_IMAGE`（= `registry.gitlab.com/<namespace>/<project>`），别自己拼字符串——镜像路径必须与项目路径一致。

⚠️ **GitLab 侧会清理旧 nightly 镜像标签**（只保留最近 3 个）：免费版容器镜像有 per-project namespace 配额，每天一个 nightly 标签不清理迟早撑爆。走 GitLab REST API（`/projects/:id/registry/repositories` + `DELETE .../tags/<tag>`），清理是旁路，失败只告警；只有 `CI_JOB_TOKEN` 时可能没有删除权限（配 `GL_REGISTRY_USER`/`GL_REGISTRY_TOKEN` 后重跑可清理）。

⚠️ **首次启用前要先把 `.gitlab/` 同步到 GitLab master**（`make sync`）——GitLab 跑的是 master 上的配置，master 上还没这个文件时，镜像触发的流水线里既没有镜像 job，旧版 release job 的规则也拦不住它（会顺带发一遍 Release）。

镜像侧的流水线文件都在**本仓库**里（靠 `make sync` 推到各镜像平台后由那边执行）：

| 平台                     | 流水线文件                                                                               | 触发方式                                                                               |
|--------------------------|------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------|
| GitLab（`dtapps/ikuai`） | `.gitlab-ci.yml` + `.gitlab/workflows/release.yml` + `.gitlab/workflows/build-image.yml` | GitLab trigger token（`variables[VERSION]`；镜像流水线另传 `variables[IMAGE_SYNC]=1`） |
| Gitee（`dtapps/ikuai`）  | `.workflow/release.yml` + `scripts/ci/gitee-release-*.js`                                | Webhook（`event=ikuai-release`）                                                       |
| GitCode（`dtapp/ikuai`） | `.gitcode/workflows/release.yml`                                                         | `workflow_dispatch`（`inputs.version`）                                                |

镜像侧一般只搬运 GitHub 已发布的 tag，不解析版本号；正文复用 GitHub 的那份，只把仓库链接替换成各平台自己的域名（GitLab 的直链是 `/-/releases/<tag>/downloads/<file>`，与 GitHub 的 `/releases/download/<tag>/<file>` 不是一个路由，只换域名会 404）。**Gitee 是例外**：其全局参数 `DOWNLOAD_SOURCE=cnb`（默认）| `github` 决定单次发布从哪个平台搬附件，绝不混用（包里注入了 `RepoSource`，客户端据此选升级通道）；为空按 cnb、其它值报错。cnb 源正文本地生成，全程不碰 GitHub API；github 源取 GitHub Release 元数据。

⚠️ **两个源的平台仓库都是私有的**，附件下载各有各的硬约束：

| 源       | 附件清单 / 大小                                                                                                                                                             | 下载地址                                                                                                            | 鉴权                                                                                                                |
|----------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------|
| `cnb`    | 有 `IKUAI_CNB_TOKEN`：走 CNB OpenAPI 元数据（`GET https://api.cnb.cool/<repo>/-/releases/tags/<tag>`），拿到权威清单与精确字节数；无令牌：固定清单 + `Range: bytes=1-` 探测 | 有令牌用 `asset.url`（`api.cnb.cool` 的程序化下载 URL，302 到有时效的对象存储地址）；无令牌用 `cnb.cool` 的网页地址 | `Authorization: Bearer <IKUAI_CNB_TOKEN>`（令牌需 `repo-release:r` 权限；401 时自动改试不带 `Bearer` 前缀的裸令牌） |
| `github` | GitHub Release 元数据                                                                                                                                                       | `browser_download_url`；私有仓库鉴权失败时改走 API 资产端点（`Accept: application/octet-stream`）                   | `Authorization: token <IKUAI_GITHUB_TOKEN>`                                                                         |

私有仓库的附件**没有第三方加速代理可用**（daocloud / ghfast.top / gh-proxy.com 都是匿名公开代理，对私有附件一律 404）；脚本会识别出私有的 GitHub 仓库并自动跳过这三个代理。CNB 侧则是 `cnb.cool` 的网页下载地址对私有附件一律 404（官方 issue #2675），必须走 `api.cnb.cool` 的 OpenAPI 地址。两边的令牌都只发给平台自己的域名，重定向到 CDN / 对象存储时自动摘掉。

Gitee 侧在 `VERSION` 为空时调 `gitee-release-download.js --resolve-tag` 查最新 tag，再 source `resolve-prerelease.sh` 按版本号后缀判预发布。

**需要配置的凭据**（未配置则对应平台静默跳过，不影响发版）：

| Secret                      | 用在哪           | 说明                                                                                                                                   |
|-----------------------------|------------------|----------------------------------------------------------------------------------------------------------------------------------------|
| `SYNC_CNB_TOKEN`            | GitHub → CNB     | CNB 个人访问令牌（repo 读写；Open API 触发另需 `repo-cnb-trigger:rw`），触发 `api_trigger_release` 与 `api_trigger_build_docker_image` |
| `SYNC_GITEE_WEBHOOK_URL`    | GitHub → Gitee   | Gitee 流水线详情页的 Webhook 触发地址                                                                                                  |
| `SYNC_GITEE_TOKEN`          | GitHub → Gitee   | Gitee 私人令牌（repo 读写）                                                                                                            |
| `SYNC_GITLAB_TRIGGER_TOKEN` | GitHub → GitLab  | GitLab pipeline trigger token（`glptt-` 开头），触发 Release 同步与镜像同步                                                            |
| `SYNC_GITCODE_TOKEN`        | GitHub → GitCode | GitCode 个人访问令牌（repo 读写）                                                                                                      |
| `SERVERCHAN_SENDKEY`        | 通知             | ServerChan3 推送 key（`SCTxxx` 或 `sctp{uid}t...`）                                                                                    |

镜像平台侧还需要各自的令牌：Gitee 的 `IKUAI_GITEE_TOKEN`（流水线全局参数）、GitCode 的 `GITCODE_TOKEN`（仓库密钥）。GitHub 只读令牌统一叫 `IKUAI_GITHUB_TOKEN`（GitLab / Gitee / GitCode 三处同名，源头是 `cnb.cool/dtapp/envs` 的 `github.yml`）：一是绕开 `api.github.com` 的 60 次/小时匿名限额，二是**私有仓库的附件只能带令牌直连下载**（GitLab / GitCode 用 `curl -H "Authorization: token …"` 走 `browser_download_url`，Gitee 用 `gitee-release-download.js`）。Gitee 侧另有一个 CNB 令牌 `IKUAI_CNB_TOKEN`（同名参数，CNB 访问令牌，需 `repo-release:r` 权限），用于 `DOWNLOAD_SOURCE=cnb` 时读 CNB OpenAPI 元数据并下载私有仓库的附件；`DOWNLOAD_SOURCE=github` 时用它。缺任一个令牌，对应源的发布会在流水线里直接报错退出（私有仓库本来也下不到附件）。

GitLab 侧的镜像同步变量（在 GitLab 项目里配，不在 GitHub）：`GL_REGISTRY_USER` + `GL_REGISTRY_TOKEN`（PAT，需 `write_registry`；用于删旧 nightly 标签，只配 job token 时删不掉）、`IMAGE_SOURCE_TOKEN`（GHCR 包设为私有时才需要，`read:packages`）。推镜像本身不配也能跑：优先用 GitLab 自动注入的 `CI_REGISTRY_USER`/`CI_REGISTRY_PASSWORD`（Registry Deploy Token），否则退回 `CI_JOB_TOKEN`（需项目允许 job token 推镜像）。

⚠️ **各平台的 nightly 清理是各自为政的**：GitHub 删掉的旧 nightly 不会传播到其它平台，各镜像流水线只能按自己的 Release 列表收敛到 3 个。CNB 已不再定时出 nightly；若曾用按钮手动发过 nightly，仍需在 CNB 页面手动删（流水线里没有可用的 CNB Open API 令牌，清理步骤会自动跳过）。

### commit 输入的语义（两个平台不一样）

| 平台   | `commit` 输入的含义                                                                                                       |
|--------|---------------------------------------------------------------------------------------------------------------------------|
| GitHub | **构建这个提交**：`checkout` 的 `ref` 取 `inputs.commit                                                                   |
| CNB    | **只做校验**：CNB 的按钮挂在分支详情页，触发提交由平台决定，`git:release` 也没法指定 tag 的目标提交；填了不等于一致就报错 |

⚠️ GitHub 侧每个 job 的 `checkout` 都必须带 `ref: ${{ inputs.commit || github.sha }}`：漏掉哪个 job，哪个 job 就会去构建/发布**默认分支的最新提交**，出现「填了 commit 却构建了别的提交」「tag 指向 A、产物却是 B」。当前 `release.yml` 的 `build` 与 `release` 两个 job、`build-image.yml` 的 `binaries` 与 `image` 两个 job 都要带。

## 已知遗留问题

改到相关区域时注意，避免误判：

1. **`internal/gin_server/server.go` 的注释错位**：约 81/84 行两处注释写反了（写“Gzip 压缩”处实际挂的是 CORS，写“CORS”处实际是 Gzip），真实顺序以代码为准。
2. **`cmd/backend/Taskfile.yml`** 是早期 Wails3 桌面项目的遗留文件，与当前 Gin 服务无关；根目录 `Taskfile.yml` 只提供 dev 快捷方式。
3. **`cmd/backend/Dockerfile`** 的 ARG/ENV 里有 `HTTP_PORT`、`DEVICE_CODE`、`DEVICE_NAME`，但 `internal/helper/sys_env/env.go` 并不读取这些变量，属遗留。
4. **`internal/initialize/ent.go` 末尾**的 `MigrateOldData` 及 `main.go` 对应调用已整体注释，旧数据迁移是死代码。
5. **`internal/manager/mixed_manager`** 的 gRPC 分流分支为空，启动日志里的 “MCP + gRPC” 是预留骨架，当前没有这两类服务。
6. **优雅关闭**（`cmd/backend/main.go`）：`mixedMgr.Stop(ctx)` 用 `go` 派发且无 Wait，进行中的请求不保证在 30s 窗口内排空；关闭路径重新 `NewManager` 的写法因 `sync.Once` 单例实际返回启动实例。
7. `handlers/common.go` 里的 `renderHTML*` 系列与 `TriggerHTMX`、`BindJSONWithDefaults` 等是已定义但暂无调用方的预留设施。
