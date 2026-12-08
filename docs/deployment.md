# 部署指南

本项目是单二进制应用：一个 Go 可执行文件（自带前端资源）+ 一个可写的 `data/` 目录即可运行。本文覆盖产物构建、裸机与 Docker 部署、环境变量、数据管理、升级与版本发布。架构背景见[架构与实现说明](architecture.md)。

- [部署形态](#部署形态)
- [构建产物](#构建产物)
- [裸机部署](#裸机部署)
- [Docker 部署](#docker-部署)
- [环境变量参考](#环境变量参考)
- [数据与日志管理](#数据与日志管理)
- [升级与回滚](#升级与回滚)
- [反向代理](#反向代理)
- [版本发布与产物获取](#版本发布与产物获取)

## 部署形态

| 组件    | 说明                                                                                       |
|---------|--------------------------------------------------------------------------------------------|
| 二进制  | 自包含：前端模板与静态资源通过 `//go:embed` 打包，SQLite 驱动纯 Go，无外部依赖             |
| `data/` | 业务库 `ent.db` 与日志库 `ent_log.db`（`LOG_DB_ENABLE=true` 时创建），启动时自动建目录建表 |
| `logs/` | 六路 slog 日志文件，lumberjack 自动轮转                                                    |
| `temp/` | 运行时临时目录                                                                             |

数据采集由内置 gocron 调度（最快 3 分钟粒度），不依赖外部数据库、消息队列或 agent。

## 构建产物

```bash
make build-frontend          # 仅在改过 cmd/frontend 源码后需要（产物已提交）
make goreleaser-release      # 发布构建：GoReleaser 出 Linux amd64/arm64 归档、deb/rpm/apk、pkg.tar.zst 与 SHA256SUMS，产物在 dist/
make goreleaser-snapshot     # 本地试跑，不创建 Release
```

构建细节：

- 发布流水线用 GoReleaser（`.goreleaser.yaml`）统一构建，`make goreleaser-release` 内部先构建前端，再交叉编译并打包到 `dist/`；deb/rpm/apk/pkg.tar.zst 全部由 GoReleaser 的 nfpms 直接生成，包内版本由 nfpm 把 RawVersion 的预发布段转成 `~` 形式（如 `1.2.3~rc.1`），`SHA256SUMS` 由 checksum 阶段原生覆盖全部产物。流水线上传 `dist/` 下的压缩包、Linux 系统包与 `SHA256SUMS`（不碰 metadata 与构建目录）。版本命名口径见 `.goreleaser.yaml` 头部注释。
- 编译命令统一为 `CGO_ENABLED=0 go build -trimpath`，静态链接，可放任意 Linux 发行版或 Alpine 容器。
- 版本信息经 `-ldflags` 注入 `internal/global`：发版流水线在 tag 创建前构建，版本名由 `GORELEASER_CURRENT_TAG` 提供（Makefile 从 `VERSION` 生成）；本地请显式传 `make goreleaser-release VERSION=v1.2.3`。
- 归档与 deb/rpm/apk/pkg.tar.zst 全部由 GoReleaser 直接产出（nfpms 同一条目、文件名差异在 overrides）。UPX 压缩默认开启，本机或 CI 容器没有 `upx` 时自动跳过；显式关闭用 `make goreleaser-release GORELEASER_UPX_LINUX_ENABLED=false`。需要更多平台 / 包格式时改 `.goreleaser.yaml` 与 `scripts/packaging/`。

## 裸机部署

```bash
# 目标机上
mkdir -p /opt/ikuai && cd /opt/ikuai
# 放入二进制（如发布包内 dist/ikuai_linux_amd64_v1/ikuai-linux-amd64，或压缩包里的 ikuai-linux-amd64）
chmod +x ikuai-linux-amd64
SERVER_ADDR=0.0.0.0:8080 ./ikuai-linux-amd64
```

要点：

- 工作目录下会自动创建 `data/`、`logs/`、`temp/`，确保运行用户对工作目录有写权限。
- 默认监听 `0.0.0.0:8080`，用 `SERVER_ADDR` 改地址端口。
- 生产环境建议把 `LOG_DB_ENABLE` 保持默认 `false`（HTTP 请求日志会明显增大写盘量）；`ENABLE_LOG` 控制访问日志，同理。
- systemd 托管可直接用仓库自带脚本：`sudo sh scripts/install.sh [tag 或二进制路径]`（默认从 Release 下载最新正式版安装到 `/opt/ikuai` 并开机自启；系统语言/时区为中文/东八区走 CNB 源（需 `CNB_TOKEN`，权限 `repo-release:r`），否则走 GitHub；可用 `IKUAI_SOURCE` 强制指定），卸载用 `sudo sh scripts/uninstall.sh [--purge]`（默认保留采集数据）。unit 文件按需自建时参考下方示例：

```ini
[Unit]
Description=iKuai Monitor Panel
After=network-online.target

[Service]
WorkingDirectory=/opt/ikuai
ExecStart=/opt/ikuai/ikuai-linux-amd64
Environment=SERVER_ADDR=0.0.0.0:8080
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动后先访问 `/account` 添加 iKuai / SmartDNS / AdGuard Home 的连接信息，定时任务即开始采集（`TASK_RUN_IMMEDIATELY=true` 默认启动即跑一轮）。

## Docker 部署

`cmd/backend/docker-compose.yml`：

```yaml
services:
  ikuai:
    image: docker.cnb.cool/dtapp/ikuai/backend:latest
    container_name: ikuai
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - DEBUG=true
      - SERVER_ADDR=0.0.0.0:8080
    volumes:
      - /etc/localtime:/etc/localtime:ro
      - ./data:/app/data
      - ./logs:/app/logs
      - ./temp:/app/temp
```

关键事实：

- **镜像内不编译**。`.github/docker/Dockerfile.backend`（CNB 侧为 `.cnb/docker/Dockerfile.backend`）直接 `COPY dist/ikuai_linux_${TARGETARCH}_*/ikuai-linux-${TARGETARCH}`，所以自建镜像必须先 `make goreleaser-release VERSION=v1.2.3`，并以**仓库根**为构建上下文：`docker build -f .github/docker/Dockerfile.backend .`。
- compose 未定义 healthcheck（服务也没有健康检查端点），按需自行加 TCP 探活。
- 镜像内 `TZ=Asia/Shanghai`；`data/`、`logs/`、`temp/` 必须挂卷，否则容器重建即丢数据。
- 示例 compose 里 `DEBUG=true` 是为了调试方便，生产建议去掉（影响日志级别与 Gin 模式）。
- 镜像发布：CNB 流水线实际推送 `${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`，正式版额外推 `:latest`（预发布不覆盖 `:latest`）。compose 里引用的 `docker.cnb.cool/dtapp/ikuai/backend:latest` 与该产物命名并不一致，自建部署时以流水线实际输出地址为准。GitHub 侧只推 GHCR（`ghcr.io/dtapps/ikuai`），不触发 CNB；CNB 镜像由自己的定时或页面按钮流水线独立构建。

## 环境变量参考

全部配置来自环境变量（`internal/helper/sys_env/env.go` 读取），都有内置默认值，最小部署不需要任何配置。Makefile 开发场景会自动加载 `.env`；容器场景用 `-e` 或 compose `environment` 传入。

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
| `TASK_RUN_IMMEDIATELY` | `true`                                                                                          | 启动时立即执行一轮采集                          |
| `ESA_IDENTITY`         | 空                                                                                              | ESA 验证码身份；为空则验证码功能整体关闭        |
| `ESA_SCENE_ID`         | 空                                                                                              | ESA 验证码场景 ID                               |

**iKuai / SmartDNS / AdGuard Home 的地址与凭据不在环境变量里**，存在数据库账号表（`ikuai_account` 等），通过 `/account` 页面维护——凭据随库走，迁移 `data/ent.db` 即随迁。

## 数据与日志管理

### 数据库

- 两个 SQLite 文件：`data/ent.db`（业务）与 `data/ent_log.db`（HTTP 请求日志，默认不启用）。DSN 启用 WAL 模式与 5s busy_timeout，连接池固定 1 连接。
- 表结构由启动时 `Schema.Create` 自动迁移，无需手工初始化。
- **备份**：SQLite WAL 模式下直接 cp 可能拿到不一致快照，建议二选一：
  - 停服务（或 systemd stop）后拷贝 `data/ent.db`（连同 `-wal`/`-shm` 文件）；
  - 或在线执行 `sqlite3 data/ent.db ".backup '/backup/ent.db'"`。
- 数据规模：业务表按“账号数 × 自然键”缓慢增长；`monitor_metric_raw` 由 Hook 自动清理 7 天前数据，`http_log` 保留 12 小时。见[数据模型](data-model.md)。

### 日志

`logs/` 下按来源分文件（`slog_backend.log`、`gin_backend.log`、`gocron_backend.log` 等），lumberjack 轮转参数按构建版本分档：

| 档位                      | MaxSize | MaxAge | MaxBackups |
|---------------------------|---------|--------|------------|
| dev（`Version == "dev"`） | 3 MB    | 1 天   | 5          |
| 正式版                    | 2 MB    | 15 天  | 150        |

## 升级与回滚

1. 替换二进制（或改 compose 镜像 tag）后重启即可，schema 在启动时自动迁移。
2. **注意迁移是单向的**：`Schema.Create` 只加列建表，不删旧列；新版本建出的库在旧版本上一般能跑，但无保证。回滚前备份 `data/ent.db`。
3. `Version` / `GitCommit` / `BuildTime` 会打印在启动日志里，可用于确认运行中的版本。

## 反向代理

单端口多协议设计下，代理层只需普通 HTTP 转发，无 WebSocket 端点（SmartDNS 的 WebSocket 是**出站**采集连接，与入站无关）：

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_read_timeout 120s;   # 服务端 IdleTimeout 为 120s，建议对齐
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
}
```

- 页面依赖 HTMX 响应头（`HX-Trigger`、`HX-Content-Sig`），Nginx 默认放行单跳响应头，无需额外配置；若有多级代理注意不要过滤 `HX-*` 头。
- 启用了 ESA 验证码时，前端依赖对 `/captcha`、`/captcha/verify` 的 POST 透传及 Cookie `site_trusted`，常规配置即可。

## 版本发布与产物获取

- **CNB（主平台）**：`release.yml` 由仓库页面按钮“打包 Go 项目”（`web_trigger_release`）手动发版；GoReleaser 一次构建 Linux amd64/arm64 的归档与 deb/rpm/pkg.tar.zst，生成 `SHA256SUMS` 后创建 Release 并上传附件，不产出 Windows / macOS / AppImage / fpk 产物。“打包 Docker 镜像”每天北京时间 00:00 定时构建 nightly，也可点击页面按钮手动构建并推送 `${CNB_DOCKER_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`（正式版另推 `:latest`）。
- **OCI 制品**：`build-oci.yml` 每天北京时间 00:00 定时发布 nightly，也可点击“发布 OCI 制品”手动触发。制品地址为 `${CNB_OCI_REGISTRY}/${CNB_REPO_SLUG_LOWERCASE}:${version}`，包含 Linux amd64/arm64 压缩包、Linux 系统包和 `SHA256SUMS`；正式版另推 `:latest`。拉取示例：`oras pull oci.cnb.cool/dtapp/ikuai:v1.2.3`。
- **Helm Chart**：`build-helm.yml` 每天北京时间 00:00 定时发布 nightly，也可点击“发布 Helm Chart”手动触发。独立打包 `charts/ikuai` 并推送到同名 Helm 制品库，Chart 版本与发布版本一致。拉取示例：`helm pull oci://helm.cnb.cool/dtapp/ikuai --version 1.2.3`；Chart 默认使用当前 CNB 镜像、服务端口 `80`（容器 `8080`），并持久化 `data/`、`logs/`、`temp/`。
- **GitHub（备用）**：`release.yml` / `build-image.yml` / `build-oci.yml` / `build-helm.yml` 支持手动触发（workflow_dispatch）与每天 UTC 00:00 的定时 nightly（`schedule`，版本号固定 `nightly`）。镜像推 `ghcr.io/dtapps/ikuai`；通用 OCI 制品推 `ghcr.io/dtapps/ikuai/artifacts/ikuai`，正式版另推 `:latest`；Helm Chart 推 `oci://ghcr.io/dtapps/ikuai/charts`，最终 Chart 地址为 `oci://ghcr.io/dtapps/ikuai/charts/ikuai`，Chart 版本与发布版本一致，默认镜像仓库在打包前动态替换为 `ghcr.io/dtapps/ikuai`。GitHub 制品只推 GHCR，不触发 CNB，见[开发指南 › CI 概览](development.md#ci-概览)。

### 版本号与预发布判定

版本号由按钮输入，**预发布与否只看版本号后缀**，不需要也不接受人工勾选“是不是预发布”（布尔输入会和版本号打架）：

| 版本号                    | 含义                   | Release 预发布 | Docker / OCI `:latest` |
|---------------------------|------------------------|----------------|------------------------|
| `v1.2.3` / `1.2.3`        | 正式版                 | 不勾选         | 推送并覆盖             |
| `v1.2.3-rc.1`             | 预发布（rc 渠道）      | 勾选           | 不推送                 |
| `v1.2.3-beta.1`           | 预发布（beta 渠道）    | 勾选           | 不推送                 |
| `v1.2.3-alpha.1`          | 预发布（alpha 渠道）   | 勾选           | 不推送                 |
| `v1.2.3-nightly.20260101` | 预发布（nightly 渠道） | 勾选           | 不推送                 |

- GitHub Release 使用 `dtapps/release-version-action@main`；CNB 的 `release.yml` / `build-image.yml` / `build-oci.yml` / `build-helm.yml` 使用 `release-version` 插件，GitHub 的 `build-image.yml` 使用同系列 Action。
- 更新内容的渠道对比在 `scripts/ci/release-changelog.sh`：新增预发布渠道要同步它的渠道判定与 tag 正则，否则该渠道的更新内容会找错对比基准。
- 输入会先归一化：去掉空白、缺 `v` 前缀时补上；空版本号与含非法字符（引号、分号、斜杠等）的输入直接让流水线失败，避免打出 `:v` 这种非法标签、或破坏 Release 参数。
- CNB 侧把 `tag` / `title` / `descriptionFromFile` / `preRelease` 写进运行时生成的 JSON 再由 `git:release` 的 `optionsFrom` 读取，而不是用 `options: preRelease: ${...}` 插值——`preRelease` 类型是严格的 Boolean，插值产出的是字符串 `"false"`，字符串容易被当成真值，会把正式版也勾成预发布。
- 预发布版本的 Release 标题带 `(预发布)` 后缀，便于在列表里区分；预发布镜像只推 `:<版本号>`，不会顶掉稳定版用户的 `:latest`。
- 改了 CNB 或 GitHub 镜像流水线使用的脚本正则，先跑 `bash scripts/ci/resolve-prerelease.sh --self-test`；GitHub Release 的版本逻辑在 `dtapps/release-version-action` 中。

### Release 正文

发布说明的格式也只有一份实现：`scripts/ci/render-release-body.sh`，CNB 与 GitHub 两条发布流水线都调用它，两边发出来的 Release 结构一致：

- 预发布在最顶部单独警示并给出「最新正式版」入口，避免用户滚到底才发现是预发布版；
- 「发布信息」列出版本号、发布类型（正式 / 预发布）与构建时间；
- 「下载」表从产物目录实际扫描生成，说明列由 `scripts/ci/describe-artifact.sh` 统一生成，标明这是哪个平台的程序包（如 Debian/Ubuntu 程序包），附 `SHA256SUMS` 时才会写校验说明；
- 「更新内容」来自 changelog，取不到时兜底成「暂无更新内容。」；
- 产物为空时输出提示而不是空表格；CNB 侧打包无产物会直接失败，不会发出零附件的 Release。

改了正文格式先跑 `bash scripts/ci/render-release-body.sh --self-test`（假产物 + 正式版 / 预发布 / 空目录三种场景）。
