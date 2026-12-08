# iKuai 监控面板

单二进制部署的网络监控面板。它把 **爱快（iKuai）路由**、**SmartDNS**、**AdGuard Home** 三套系统的数据周期性拉到本地 SQLite，再渲染成统一的 Web 仪表盘，用于观察终端在线、应用流量、DNS 审计、线路与系统负载。

项目不做实时代理，数据来自定时采集（最快 3 分钟一个粒度），因此部署成本极低：一个 Go 二进制 + 一个 `data/` 目录即可运行。

<div align="center">

[![CNB 版本](https://cnb.cool/dtapp/ikuai/-/badge/release)](https://cnb.cool/dtapp/ikuai/-/badge/release.link) [![CNB Star 数](https://cnb.cool/dtapp/ikuai/-/badge/star)](https://cnb.cool/dtapp/ikuai) [![CNB Fork 数](https://cnb.cool/dtapp/ikuai/-/badge/fork)](https://cnb.cool/dtapp/ikuai) [![CNB 构建](https://cnb.cool/dtapp/ikuai/-/badge/git/latest/ci/status/push)](https://cnb.cool/dtapp/ikuai) [![CNB 覆盖率](https://cnb.cool/dtapp/ikuai/-/badge/git/latest/testing/unit/coverage)](https://cnb.cool/dtapp/ikuai/-/insights/unit-test) [![CNB PR 覆盖率](https://cnb.cool/dtapp/ikuai/-/badge/git/latest/testing/unit/coverage-pr)](https://cnb.cool/dtapp/ikuai/-/insights/unit-test) ![CNB 下载请求数](https://img.shields.io/endpoint?label=CNB%20下载请求数&url=https%3A%2F%2Fdl-stats.dtapp.net%2Fshields.json%3Fplatform%3Dcnb.cool%26repository%3D%2Fdtapp%2Fikuai)

[![CNB 漏洞](https://cnb.cool/dtapp/ikuai/-/badge/security/vulnerability/full/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/vulnerability/full/latest.link) [![CNB 漏洞差异](https://cnb.cool/dtapp/ikuai/-/badge/security/vulnerability/diff/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/vulnerability/diff/latest.link) [![CNB 许可证](https://cnb.cool/dtapp/ikuai/-/badge/security/license/full/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/license/full/latest.link) [![CNB 许可证差异](https://cnb.cool/dtapp/ikuai/-/badge/security/license/diff/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/license/diff/latest.link) [![CNB SBOM](https://cnb.cool/dtapp/ikuai/-/badge/security/sbom/full/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/sbom/full/latest.link) [![CNB SBOM 差异](https://cnb.cool/dtapp/ikuai/-/badge/security/sbom/diff/latest)](https://cnb.cool/dtapp/ikuai/-/badge/security/sbom/diff/latest.link)

[![CNB 访问](https://commit.cool/badge/visit/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 发布频率](https://commit.cool/badge/release/frequency/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 距离上次发布](https://commit.cool/badge/release/last/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 发布总数](https://commit.cool/badge/releases/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai/-/releases) [![CNB 仓库年龄](https://commit.cool/badge/age/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 主要语言](https://commit.cool/badge/language/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 仓库许可证](https://commit.cool/badge/license/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB 存储用量](https://commit.cool/badge/usage/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB Git 存储](https://commit.cool/badge/usage/git/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB LFS 存储](https://commit.cool/badge/usage/lfs/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai) [![CNB Docker 拉取次数](https://commit.cool/badge/package/docker/pulls/dtapp/ikuai)](https://docker.cnb.cool/dtapp/ikuai)

[![GitHub 版本](https://img.shields.io/github/v/release/dtapps/ikuai?style=flat-square)](https://github.com/dtapps/ikuai/releases) [![GitHub 下载量](https://img.shields.io/github/downloads/dtapps/ikuai/total?style=flat-square)](https://github.com/dtapps/ikuai/releases) [![GitHub Star 数](https://img.shields.io/github/stars/dtapps/ikuai?style=flat-square)](https://github.com/dtapps/ikuai/stargazers) [![GitHub Fork 数](https://img.shields.io/github/forks/dtapps/ikuai?style=flat-square)](https://github.com/dtapps/ikuai/network/members) [![GitHub 许可证](https://img.shields.io/github/license/dtapps/ikuai?style=flat-square)](LICENSE) [![GitHub 支持平台](https://img.shields.io/badge/platform-Linux-007EC6?style=flat-square)](https://github.com/dtapps/ikuai) [![GitHub 构建](https://img.shields.io/github/actions/workflow/status/dtapps/ikuai/push.yml?style=flat-square)](https://github.com/dtapps/ikuai/actions/workflows/push.yml) [![Codecov](https://img.shields.io/codecov/c/github/dtapps/ikuai?style=flat-square&label=Codecov&logo=codecov)](https://codecov.io/gh/dtapps/ikuai) [![Coveralls](https://img.shields.io/coveralls/github/dtapps/ikuai?style=flat-square&label=Coveralls&logo=coveralls)](https://coveralls.io/github/dtapps/ikuai) ![GitHub 下载请求数](https://img.shields.io/endpoint?label=GitHub%20下载请求数&url=https%3A%2F%2Fdl-stats.dtapp.top%2Fshields.json%3Fplatform%3Dgithub.com%26repository%3D%2Fdtapps%2Fikuai)

[![GitHub 访问](https://visitor-badge.laobi.icu/badge?page_id=github/dtapps/ikuai)](https://github.com/dtapps/ikuai) [![GitHub 距离上次发布](https://img.shields.io/github/release-date/dtapps/ikuai)](https://github.com/dtapps/ikuai) [![GitHub 仓库年龄](https://img.shields.io/github/created-at/dtapps/ikuai)](https://github.com/dtapps/ikuai) [![GitHub 主要语言](https://img.shields.io/github/languages/top/dtapps/ikuai)](https://github.com/dtapps/ikuai) [![GitHub 存储用量](https://img.shields.io/github/repo-size/dtapps/ikuai)](https://github.com/dtapps/ikuai) [![GHCR ikuai 拉取次数](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fghcr-badge.elias.eu.org%2Fapi%2Fdtapps%2Fikuai&query=downloadCount&label=ghcr%20ikuai%20pulls&logo=docker&logoColor=white&color=2496ed)](https://github.com/dtapps/ikuai/pkgs/container/ikuai)

</div>

## 功能

- **应用流量监控**：按行为协议/应用维度展示流量，带应用图标。
- **终端监控**：iKuai LAN 口 IPv4/IPv6 终端在线情况。
- **DNS 审计**：iKuai DNS 缓存与请求统计、SmartDNS 与 AdGuard Home 的域名/客户端 Top、每日与累计统计、深度分析页。
- **系统负载**：CPU/内存负载、会话连接数、在线用户数趋势。
- **WAN 与线路**：WAN 口概览、线路监控、IPv6 线路。
- **账号管理**：在 `/account` 页面维护上述三类服务的连接信息（地址、用户名、密码），凭据存数据库而非环境变量。
- **任务信息**：`/task-info/:name` 查看定时任务的上次/下次执行时间。

## 技术栈

| 层         | 选型                                                                                                |
|------------|-----------------------------------------------------------------------------------------------------|
| 后端       | Go 1.27.3、Gin、Ent ORM、gocron/v2、`log/slog` + lumberjack                                         |
| 存储       | SQLite（`modernc.org/sqlite`，纯 Go，`CGO_ENABLED=0`）                                              |
| 传输       | 单端口同时支持 HTTP/1.1、HTTP/2、h2c                                                                |
| 前端       | Go `html/template` + HTMX + idiomorph + TailwindCSS 4 / daisyUI + 原生 JS（无 React/Vue，无打包器） |
| 上游客户端 | resty v3、`gorilla/websocket`（SmartDNS 实时指标）、`gjson`                                         |

## 快速开始

```bash
# 1. 安装依赖（Go modules + 前端 pnpm 依赖）
make deps

# 2. 启动后端
make dev-backend
```

`make dev-backend` 会以 `DEBUG=true`、`SERVER_ADDR=0.0.0.0:9998`、`LOG_DB_ENABLE=true` 启动，访问 http://localhost:9998 。

如果直接 `go run cmd/backend/main.go`，则使用代码内置默认值，监听 **8080** 端口。

首次启动会自动创建 `data/ent.db`、`data/ent_log.db` 并完成建表，无需手工初始化数据库。

**要看到数据，必须先在 `/account` 页面添加 iKuai / SmartDNS / AdGuard Home 的账号**。添加后定时任务会立即或按周期拉取；如果想让任务在启动时马上跑一轮，确认 `TASK_RUN_IMMEDIATELY=true`（默认即为 true）。

前端样式热更新（改 CSS 不用重启后端）另开一个终端：

```bash
make dev-frontend
```

## 常用命令

所有命令都在仓库根目录执行（Makefile 是主入口，`task` 只做 dev 快捷方式）。

| 命令                            | 作用                                                                                     |
|---------------------------------|------------------------------------------------------------------------------------------|
| `make` / `make setup`           | 默认目标，等价于 `make deps`                                                             |
| `make deps`                     | `go mod tidy` + `go mod download` + `pnpm install`                                       |
| `make update-deps`              | 升级 Go 与前端依赖                                                                       |
| `make dev-backend`              | 本地启动后端（9998）                                                                     |
| `make dev-frontend`             | Tailwind watch + 同步 htmx/idiomorph 到 `cmd/backend/static`                             |
| `make build-frontend`           | 构建前端资源到 `cmd/backend/static`                                                      |
| `make goreleaser-snapshot`      | GoReleaser 快照构建（无需 tag），产物在 `dist/`                                          |
| `make goreleaser-release`       | GoReleaser 发布构建，需传 `VERSION=v1.2.3`，产物在 `dist/`                               |
| `make check-go`                 | `golangci-lint fmt` + `golangci-lint run`（tags `goolm,stdjson`）                        |
| `make check-node`               | `pnpm install --frozen-lockfile` + `audit` + `outdated` + `lint` + `lint:unused`（knip） |
| `make check`                    | 后端与前端检查                                                                           |
| `make format`                   | 依次格式化 Go / YAML / Markdown / Shell / Dockerfile                                     |
| `make push` / `make push-force` | 推送当前分支                                                                             |
| `make sync-*`                   | 由 `scripts/sync-repo.sh` 提供的仓库镜像同步                                             |

注意：没有 `make run`、`make test`、`make docker`、`make release` 这些目标；测试用 `go test ./internal/...` 与 `pnpm --dir cmd/frontend test`，覆盖率用 `make cover-go` / `make cover-node`。

## 配置

配置全部来自环境变量，由 `internal/helper/sys_env` 在包 `init()` 中读取；Makefile 会自动 `include .env` 并导出。所有变量都有内置默认值，**最小部署不需要任何 `.env`**。

| 变量                   | 默认值                                                                                          | 说明                                            |
|------------------------|-------------------------------------------------------------------------------------------------|-------------------------------------------------|
| `DEBUG`                | `false`                                                                                         | 调试模式；影响 Gin 模式与日志级别（Debug/Info） |
| `ENABLE_LOG`           | `false`                                                                                         | 是否记录 HTTP 请求日志                          |
| `SERVER_ADDR`          | `0.0.0.0:8080`                                                                                  | 监听地址与端口                                  |
| `DB_TYPE`              | `sqlite`                                                                                        | 业务库类型                                      |
| `DB_DSN`               | `file:data/ent.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)` | 业务库连接串                                    |
| `LOG_DB_ENABLE`        | `false`                                                                                         | 是否启用日志库                                  |
| `LOG_DB_TYPE`          | `sqlite`                                                                                        | 日志库类型                                      |
| `LOG_DB_DSN`           | `file:data/ent_log.db?...`（同上 pragma）                                                       | 日志库连接串                                    |
| `TASK_RUN_IMMEDIATELY` | `true`                                                                                          | 定时任务启动时立即执行一轮                      |
| `ESA_IDENTITY`         | 空                                                                                              | ESA 验证码身份，模板注入页面                    |
| `ESA_SCENE_ID`         | 空                                                                                              | ESA 验证码场景 ID，模板注入页面                 |

`.env.example` 只列了 ESA 两项；`ENABLE_LOG`、`SERVER_ADDR`、`DB_*` 等同样可以写进 `.env`（见 `internal/helper/sys_env/env.go`）。

**iKuai / SmartDNS / AdGuard Home 的地址与账号密码不在环境变量里**，它们存在数据库的 `ikuai_account`、`smart_dns_account`、`adguardhome_account` 表中，通过 `/account` 页面维护。

## 项目结构

```text
cmd/
  backend/         服务主程序（main.go，//go:embed views static）
    views/         Go html/template 页面（已提交，勿当产物删）
    static/        css/js/libs 静态资源（由前端构建生成后提交）
  ent/             Ent 代码生成入口（非运行时服务）
  frontend/        前端资源构建：Tailwind/daisyUI + HTMX + Vitest
docs/              文档
internal/
  core/            采集与指标计算业务核心（被定时任务调用）
  handlers/        页面与接口 handler
  gin_server/      Gin 引擎、路由、静态资源与模板函数
  gin_middleware/  content_type / cors / gzip / recovery / request_id
  manager/         mixed_manager：单端口 HTTP/1.1 + HTTP/2 + h2c
  initialize/      启动装配：日志、双数据库、gocron、HTTP 日志
  global/          全局变量（版本、各 slog、DB、调度器句柄）
  helper/          ikuai/smartdns/adguardhome 客户端 + 各类 slog 适配 + sys_env
  types/           页面与 API 的 DTO
  ent/             Ent 生成的业务库 ORM（仅 schema/ 手写）
  ent_log/         Ent 生成的日志库 ORM（仅 schema/ 手写）
scripts/           sync-repo.sh（被 make sync-* 调用）、ci/resolve-prerelease.sh（版本号归一化 + 预发布判定 + nightly 推导）、
                   ci/render-release-body.sh（Release 正文渲染，CNB 与 GitHub 共用）、
                   ci/describe-artifact.sh（下载表附件说明，正文渲染器 source 同一份）、
                   ci/release-changelog.sh（更新内容生成）
                   check.sh / format.sh / lib.sh 已写好但未被 Makefile 接线，当前不生效
data/ logs/ temp/  运行时产物（已 gitignore）
tests/             手工集成的对真实设备测试（已 gitignore，CI 不跑）
```

## 文档

- [架构与实现说明](docs/architecture.md) — 启动序列、请求链路、定时任务与数据流、数据模型、日志体系、生成代码边界
- [数据模型](docs/data-model.md) — 双库表结构、字段语义、原始指标与派生计算、写入/读取关系、数据清理
- [HTTP API 参考](docs/api.md) — 全部端点、查询参数、HTMX 行为、中间件与响应 DTO
- [开发指南](docs/development.md) — 构建与前端流水线、Ent 代码生成、检查、测试与 CI 概览
- [部署指南](docs/deployment.md) — 裸机与 Docker 部署、环境变量、数据管理、升级与发布
- [Go 测试覆盖率](docs/coverage-go.md)
- [前端测试覆盖率](docs/coverage-node.md)

## 部署

```bash
make build-frontend        # 前端资源已提交，改动过才需要
make goreleaser-release VERSION=v1.2.3   # Linux amd64/arm64 产物在 dist/，裸二进制在 dist/ikuai_linux_<arch>_*/ikuai-linux-<arch>
```

二进制自带前端资源，把单个可执行文件放到目标机、给它一个可写的 `data/` 与 `logs/` 目录即可运行；通过 `SERVER_ADDR` 改端口。

### 一键安装 / 卸载（裸机）

无需克隆仓库，一行命令远程执行（自动下载产物并注册 systemd 服务）：

```bash
# CNB 主仓库（国内推荐；私有时需带令牌：curl -H "Authorization: Bearer <CNB_TOKEN>" ...）
curl -fsSL https://cnb.cool/dtapp/ikuai/-/git/raw/master/scripts/install.sh | sudo sh
# GitHub 备用
curl -fsSL https://raw.githubusercontent.com/dtapps/ikuai/master/scripts/install.sh | sudo sh
```

指定版本 / 传参：

```bash
curl -fsSL https://cnb.cool/dtapp/ikuai/-/git/raw/master/scripts/install.sh | sudo sh -s -- v1.2.3
curl -fsSL https://cnb.cool/dtapp/ikuai/-/git/raw/master/scripts/install.sh | sudo env CNB_TOKEN=<token> sh
```

已克隆仓库的本地执行：

```bash
sudo sh scripts/install.sh                        # 下载最新正式版安装
sudo sh scripts/install.sh v1.2.3                 # 指定 tag（预发布如 v1.2.3-rc.1 需显式传）
sudo sh scripts/install.sh ./ikuai-linux-amd64    # 安装本地二进制（不联网）
sudo sh scripts/uninstall.sh                      # 卸载（保留 /opt/ikuai 下的采集数据）
sudo sh scripts/uninstall.sh --purge              # 卸载并删除整个安装目录
```

下载源按系统语言 / 时区自动选择：中文 / 东八区走 CNB 主仓库（需 `CNB_TOKEN`，权限 `repo-release:r`），否则走 GitHub；`IKUAI_SOURCE=cnb|github` 可强制指定。安装目录 `/opt/ikuai`（`IKUAI_INSTALL_DIR`）、监听地址 `0.0.0.0:8080`（`SERVER_ADDR`）均可覆盖。

> ⚠️ **面板没有任何登录鉴权**，默认监听 `0.0.0.0`。能访问该端口即可读取所有监控数据、并通过 `/account` 读写存于库中的路由器 / SmartDNS / AdGuard Home 管理员凭据；ESA 验证码只是前端遮罩，不拦截请求，传输也没有 TLS。请只部署在受信内网，对外必须经反向代理补认证与 HTTPS，详见[架构文档 › 访问控制与安全边界](docs/architecture.md#访问控制与安全边界)。

> ⚠️ 它**不只是只读监控**：`5Minute` 任务里的 IPv6 检测会在 LAN 口 `ipv6_addr` 为空时对该口执行停用→启用，属于对路由器的写操作，且没有配置项可以关闭。若不接受这种自愈抖动，可把面板账号换成只读账号——平时读取正常，但真需要自愈时那次停用/启用会失败并记错误日志。

`cmd/backend/docker-compose.yml` 提供容器方式：镜像用 `.github/docker/Dockerfile.backend`（CNB 侧为 `.cnb/docker/Dockerfile.backend`）构建，**不在镜像内编译**，直接 `COPY dist/ikuai_linux_${TARGETARCH}_*/ikuai-linux-${TARGETARCH}`，所以必须先跑 `make goreleaser-release VERSION=v1.2.3`。compose 把 `data/`、`logs/`、`temp/` 挂成卷，映射 `8080:8080`。

CI 以 CNB 为主：`.cnb.yml` + `.cnb/workflows/` 在 push 时执行 `make deps` 与 `make check`，覆盖率报告由 `push-coverage.yml` / `pull-coverage.yml` 生成但**红线门禁当前已关闭**；构建发布走 `release.yml`（GoReleaser：`make goreleaser-release`），Linux OCI 制品走 `build-oci.yml`（ORAS），Helm Chart 走 `build-helm.yml`，Code Wiki 在 `tag_push` 时生成。发布时按钮只填版本号，**预发布（`-rc` / `-beta` / `-alpha` / `-nightly` 后缀）自动判定**并勾选 Release 的 prerelease、同时不覆盖 Docker / OCI `:latest`，不接受人工勾选；CNB 发布、镜像、OCI 与 Helm 流水线及 GitHub Release 使用 `release-version` 插件 / Action。填 `nightly` 会自动展开成带日期的版本号。Release 正文由 `scripts/ci/render-release-body.sh` 统一渲染，两个平台的发布说明结构一致。

CNB 与 GitHub 各自从源码构建并发布 Release：CNB `release.yml` 提供**每天北京时间 00:00 的定时 nightly**（`crontab: 0 0 * * *`，时区 `Asia/Shanghai`）和 `master` 分支页面按钮；GitHub `release.yml` 提供**每天 UTC 00:00 的定时 nightly**（`schedule`）与手动触发。两边不再通过 API 互相触发 Release。CNB `build-image.yml` 提供每天北京时间 00:00 的定时 nightly 和页面按钮；CNB `build-oci.yml` 以相同触发把 Linux 发布产物推到 OCI 制品库，`build-helm.yml` 独立发布 Helm Chart。GitHub 的 `build-image.yml`、`build-oci.yml`、`build-helm.yml` 都在每天 UTC 00:00 定时构建并推 GHCR：OCI 制品使用 `ghcr.io/<owner>/<repo>/artifacts/ikuai`，Helm Chart 使用 `oci://ghcr.io/<owner>/<repo>/charts/ikuai`，打包 Chart 时会动态覆盖版本与默认镜像仓库，不修改仓库内 Chart 源码。Gitee 的 `.workflow` 发布工作流及独立发布脚本已移除，CNB 与 GitHub 不会触发 Gitee 发布。`.github/workflows/` 属备用远端，覆盖率与 JUnit 命令与 CNB 共用 Makefile「测试覆盖率」节；镜像构建用 `.github/docker/Dockerfile.backend`（与 `.cnb/docker/Dockerfile.backend` 一一对应，只差基础镜像），口径详见[开发指南 › CI 概览](docs/development.md#ci-概览)。

## 修改代码前须知

- `internal/ent/` 与 `internal/ent_log/` 除 `schema/` 外全部是生成代码，改表结构要改 `schema/` 再重新生成，不要直接编辑生成文件。
- `cmd/backend/static/` 与 `cmd/backend/views/` 被 `//go:embed` 内嵌，必须留在版本库里；`static/` 下的 Tailwind 产物和 htmx/idiomorph 由 `make build-frontend` / `dev-frontend` 生成，不要手工改。
- 根目录 `Taskfile.yml` 可用，但 `cmd/backend/Taskfile.yml` 是早期 Wails 项目的遗留文件，与当前 Gin 服务无关。

## 仓库

| 平台    | 地址                            |
|---------|---------------------------------|
| CNB     | https://cnb.cool/dtapp/ikuai    |
| GitHub  | https://github.com/dtapps/ikuai |
| Gitea   | https://gitea.com/dtapps/ikuai  |
| GitLab  | https://gitlab.com/dtapps/ikuai |
| Gitee   | https://gitee.com/dtapps/ikuai  |
| GitCode | https://gitcode.com/dtapp/ikuai |

## 许可证

见 [LICENSE](LICENSE) 文件。

## Star 走势

<details>
<summary><b>点击展开查看图表</b></summary>

**CNB**

[![CNB Star 走势](https://commit.cool/stars/dtapp/ikuai)](https://cnb.cool/dtapp/ikuai)

**GitHub**

[![Star 走势](https://api.star-history.com/chart?repos=dtapps/ikuai&type=date&legend=top-left)](https://www.star-history.com/?repos=dtapps%2Fikuai&type=date&legend=top-left)

</details>

## 下载量统计图

<details>
<summary><b>点击展开查看图表</b></summary>

[![下载量统计图](https://release-monitor.com/chart/dtapps/ikuai.svg?stable=5)](https://release-monitor.com/#/dtapps/ikuai)

</details>
