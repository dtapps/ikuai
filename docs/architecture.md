# 架构与实现说明

本文描述 iKuai 监控面板的实际运行时结构、代码分层与数据流。内容以当前 `master` 代码为准，文件路径与行号可直接跳转核对。

- [启动序列](#启动序列)
- [进程模型与请求链路](#进程模型与请求链路)
- [路由与页面清单](#路由与页面清单)
- [定时任务与数据流](#定时任务与数据流)
- [上游设备接入](#上游设备接入)
- [数据层](#数据层)
- [日志体系](#日志体系)
- [渲染模型](#渲染模型)
- [优雅关闭](#优雅关闭)
- [生成代码与产物边界](#生成代码与产物边界)
- [访问控制与安全边界](#访问控制与安全边界)
- [数据保留与容量](#数据保留与容量)
- [相关文档](#相关文档)

## 启动序列

入口是 [cmd/backend/main.go:28](../cmd/backend/main.go) 的 `main()`，整体是一条"先装配、后监听、再调度、最后等信号"的线性流程：

1. **注册全局 panic 捕获**：`defer` 中用标准库 `slog`（不用全局 logger，因为此时它可能尚未就绪）记录错误与 4096 字节堆栈，`time.Sleep(1s)` 等日志落盘后 `os.Exit(1)`。
2. **前端资源内嵌**：`//go:embed views static` 把 `cmd/backend/views` 与 `cmd/backend/static` 打进二进制（`embeddedFiles`）。
3. **六路日志器初始化**：按 `InitSLog` → `InitEntSLog` → `InitEntLogSLog` → `InitGocronSLog` → `InitGinSLog` → `InitHttpSLog` 顺序创建，其中 `InitGinSLog` 与 `InitGocronSLog` 会顺带把 logger 注入 `handlers` / `gin_helper` / `core`；最后 `EnsureDefaultSLog` 兜底把仍为 nil 的 logger 指回 `GvaSlog`。
4. **双数据库装配**：`InitEntDb`（业务库）与 `InitEntLogDb`（日志库），成功后把 `*ent.Client` 注入 `core` 与 `handlers` 包；`InitEntHttpLog` 安装 HTTP 日志 RoundTripper。
5. **调度器装配**：`InitGoCron` 创建 gocron，`StartGoCron` 启动。
6. **HTTP 栈装配**：`gin_server.NewManager` → `GetServer()`（建引擎、挂中间件）→ `InitResource(embeddedFiles)`（静态资源与模板函数）→ `InitRoutes()`。
7. **监听**：`mixed_manager.NewMixedServerManager(sys_env.GvaEnv.SERVER_ADDR, ginMgr, global.GvaSlog)` 后 `go mixedMgr.Run(ctx)`。
8. **注册三个周期任务**：见[定时任务与数据流](#定时任务与数据流)。
9. **阻塞等信号**：`waitForShutdown()`。

启动成功后日志里会打印 `version` / `git_commit` / `build_time`，这三个变量由 `Makefile` 的 `-ldflags` 注入，默认值为 `dev`。

## 进程模型与请求链路

单进程同时承担"Web 服务"和"采集调度"两件事，两者共享 `global` 包中的数据库与日志句柄，没有独立的 worker 进程。

一个请求的完整路径：

```text
客户端
  → mixed_manager.MixedServerManager.Run     单端口监听
      → mixedHandler 协议分流               HTTP/1.1 | HTTP/2 | h2c
      → gin.Engine
          gin.Logger                        访问日志
          gin_middleware.RecoveryMiddleware panic 恢复
          gin_middleware.RequestIDMiddleware 请求 ID
          gin_middleware.CORSMiddleware     跨域
          gin_middleware.GzipMiddleware     压缩
          gin_middleware.ContentTypeMiddleware  按路径设定响应 Content-Type
      → handlers.*
          → internal/core 读 Ent 数据 / internal/types DTO
          → handlers/render.go 渲染 html/template
```

### 单端口多协议

[internal/manager/mixed_manager/mixed_server.go:64](../internal/manager/mixed_manager/mixed_server.go) 用 Go 1.24+ 的原生 `http.Server.Protocols` / `HTTP2Config`（替代已废弃的 `golang.org/x/net/http2.ConfigureServer`）在一个端口上同时开启 HTTP/1.1、HTTP/2 与非加密 h2c。关键参数：

| 项                             | 值                                                  |
|--------------------------------|-----------------------------------------------------|
| `SendPingTimeout`              | 30s 无数据则发 PING 探测                            |
| `PingTimeout`                  | 15s 未响应即断开，清理僵尸连接                      |
| `MaxConcurrentStreams`         | 100                                                 |
| `ReadTimeout` / `WriteTimeout` | 30s                                                 |
| `IdleTimeout`                  | 120s（注释要求 ≥ Nginx `proxy_read_timeout`）       |
| `ConnState`                    | 记录连接关闭；连接被劫持（如 WebSocket 升级）时告警 |

`NewMixedServerManager` 与 `gin_server.NewManager` 都是 `sync.Once` 单例，`GetMixedServerInstance()` 可随时取回实例。

分流逻辑判断 `r.ProtoMajor == 2 && Content-Type` 前缀为 `application/grpc`，但该分支是空的——gRPC 请求会被静默丢弃而不回任何响应。启动日志写着"Gin + MCP + gRPC 共享端口"，而代码里目前没有 MCP 与 gRPC 服务，这套分流是为后续接入预留的骨架。

### Gin 中间件的真实顺序

[internal/gin_server/server.go:48](../internal/gin_server/server.go) 的 `initServer()` 顺序为 `gin.Logger` → `RecoveryMiddleware` → `RequestIDMiddleware` → `CORSMiddleware` → `GzipMiddleware`。引擎用 `gin.New()` 而非 `gin.Default()`，Logger 与 Recovery 手工挂载。

`gin.DefaultWriter` / `DefaultErrorWriter` 被替换成 `helper/gin_slog.NewSlogWriter(logger)`，因此 Gin 自身日志也会进 slog；`DEBUG=true` 时走 `gin.DebugMode`，否则 `ReleaseMode`。

注意：源码中第 81 行的注释写"Gzip 压缩 中间件"实际调用的是 `CORSMiddleware`，第 84 行注释写"CORS 中间件"实际调用 `GzipMiddleware`——注释与代码错位，但挂载顺序本身无害。

`GetServer()` 采用惰性初始化（`engine == nil` 时才 `initServer()`），这也是关闭路径能重新 `NewManager` 的前提。

## 路由与页面清单

[internal/gin_server/router.go](../internal/gin_server/router.go) 的 `InitRoutes()` 分两组。`setupWebRouter` 在引擎上挂 `ContentTypeMiddleware` 并注册页面与账号接口，`setupRespRouter` 注册资源类接口。

| 方法   | 路径                             | Handler                      | 说明                                               |
|--------|----------------------------------|------------------------------|----------------------------------------------------|
| GET    | `/` `/dashboard` `/monitor/apps` | `handlers.MonitorApps`       | 应用流量首页，三个路径同一 handler                 |
| GET    | `/monitor/dns`                   | `MonitorDNS`                 | iKuai DNS 审计                                     |
| GET    | `/monitor/devices`               | `MonitorDevices`             | 终端监控                                           |
| GET    | `/monitor/load`                  | `MonitorLoad`                | 系统负载                                           |
| GET    | `/monitor/smartdns`              | `MonitorSmartDNS`            | SmartDNS 审计                                      |
| GET    | `/monitor/smartdns/analysis`     | `MonitorSmartDNSAnalysis`    | SmartDNS 深度分析                                  |
| GET    | `/monitor/adguardhome`           | `MonitorAdGuardHome`         | AdGuard Home 审计                                  |
| GET    | `/monitor/adguardhome/analysis`  | `MonitorAdGuardHomeAnalysis` | AdGuard Home 深度分析                              |
| GET    | `/task-info/:name`               | `TaskInfo`                   | 任务上次/下次执行时间                              |
| GET    | `/account`                       | `AccountPage`                | 账号管理页                                         |
| POST   | `/account/:service/add`          | `AccountAdd`                 | 新增某类服务账号                                   |
| POST   | `/account/:service/update`       | `AccountUpdate`              | 更新账号                                           |
| DELETE | `/account/:service/:id`          | `AccountDelete`              | 删除账号                                           |
| POST   | `/captcha` `/captcha/verify`     | `Captcha` / `Verify`         | ESA 验证码校验，通过后写 24h `site_trusted` Cookie |
| GET    | `/icons/:appid.png`              | 内联                         | 应用图标代理，内存缓存 1h                          |

两个值得了解的实现细节：

- **`/task-info/:name`** 对 HTMX 请求读取 gocron 的任务列表返回上次/下次执行时间；非 HTMX 请求返回 `Status: "Ok"` 的空数据。任务查找在 `helper/go_cron`。
- **`/icons/:appid.png`** 回源阿里云 OSS（`.../images/protocols/v4/<appid>.png`），带浏览器 UA 与 5s 超时；失败时返回内嵌的默认 SVG 并给 1h 缓存，成功给 24h 缓存。

路由层面没有 WebSocket 端点，也没有静态资源路由——静态文件由 `InitResource` 装载，页面渲染走模板。

## 定时任务与数据流

三个任务都是 `gocron.DurationJob`，统一带 `WithSingletonMode(LimitModeReschedule)`（上一轮未结束则跳过而非排队），并在 `TASK_RUN_IMMEDIATELY=true`（默认）时附加 `WithStartImmediately()`。事件监听由 `helper/gocron_slog` 提供 Panic / Before / After 三个周期任务监听器。注册位置：[cmd/backend/main.go:124-168](../cmd/backend/main.go)。

| 名称       | 周期 | 调用                                                                                                                                                                |
|------------|------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `3Minute`  | 3m   | `core.StartSyncIkuaiOr3Minute` — 终端监控 IPv4/IPv6                                                                                                                 |
| `5Minute`  | 5m   | `StartSyncIkuaiOr5MinuteDetection`、`StartSyncIkuaiOr5Minute`、`StartSyncSmartDNSOr5Minute`、`StartSyncAdGuardHomeOr5Minute`，再 `time.Sleep(3s)` 后 `core.CalcJob` |
| `15Minute` | 15m  | `core.StartSyncIkuaiOr15Minute` — WAN 概览、线路监控、IPv6 线路、月度负载                                                                                           |

`5Minute` 里那个 3 秒 sleep 是刻意的：先等采集写入落库，再基于原始数据计算派生指标。间隔与 sleep 时长都是硬编码常量，不可配置。

**`StartSyncIkuaiOr5MinuteDetection` 是全项目唯一会改写上游设备配置的采集任务**，其余任务对设备只读。它的自愈逻辑在 [internal/core/sync_ikuai.go:240-276](../internal/core/sync_ikuai.go)：遍历 iKuai 内网 IPv6 设置，若某个 LAN 口的 `ipv6_addr` 为空，就对该口依次调用 `GetIpv6LanDataAndLanTotalDisabled` 与 `GetIpv6LanDataAndLanTotalEnabled`（原本已启用的先停再启，未启用的直接启），靠一次开关抖动让路由器重新下发 IPv6。代价是每 5 分钟就可能让一个异常 LAN 口断流一次，且这台面板因此必须持有可写权限的路由器账号——见[访问控制与安全边界](#访问控制与安全边界)。

### 采集的统一模式

`internal/core/sync_ikuai.go`、`sync_smartdns.go`、`sync_adguardhome.go` 共用同一套骨架：

```text
查询数据库中全部账号
  → errgroup.WithContext（SetMaxConcurrent(1)）逐账号处理
      → helper.GetOrCreateClient  （带 cookiejar 的客户端，ttlcache 缓存 + singleflight）
      → 包一层 http_log.LoggingRoundTripper  （请求日志入 ent_log）
      → Login                     失败则把账号 is_online 置 false
      → Record*                   调上游接口、写 Ent 表
```

并发上限来自 `internal/core/config.go:6` 的 `MaxConcurrent = 1`，各 `sync_*.go` 统一用 `eg.SetLimit(MaxConcurrent)` 串行逐账号处理（同文件保留了改为 `10` 的注释）。`3Minute` 等任务的执行时长因此直接受账号数量影响，`LimitModeReschedule` 会静默吞掉超时的那一轮。

### 指标计算

`core.CalcJob` 调用 12 个 `Calc*All`，核心是泛型 `CalcDeltaFromRaw`：从 `monitor_metric_raw` 里保存的**单调递增原始计数器**算出区间增量，再写入各 Top / daily_stats / stats_total 表。这意味着原始表是派生指标的唯一真相源——`monitor_metric_raw` 缺一段，对应的历史曲线就补不回来。

SmartDNS 与 AdGuard Home 的同步各自带 `Increased*` 增长计算；AdGuard Home 会按 `time.Now()` 反推最近 90 天的日期逐日补数据。

## 上游设备接入

三类上游都是各设备自带的 Web 管理 API，没有官方 SDK，凭据来自数据库账号表。

| 系统         | 位置                          | 协议要点                                                                                                         |
|--------------|-------------------------------|------------------------------------------------------------------------------------------------------------------|
| iKuai        | `internal/helper/ikuai`       | `Action/call` 自定义 JSON 协议，resty 客户端 + login 拿 cookie；`ttlcache` + `singleflight` 复用会话             |
| SmartDNS     | `internal/helper/smartdns`    | `api.go` 走 HTTP `/api/...`；`ws.go` 用 `gorilla/websocket` 连 `wss://<host>/api/stats/metrics` 抓仪表盘实时指标 |
| AdGuard Home | `internal/helper/adguardhome` | REST `/control/stats` 等，基础认证                                                                               |

上游协议的结构体（`ControlStats`、`MetricsMessage`、`LoginRequest`、`CommonRequest`）定义在各 helper 的 `api.go` / `client.go` 内，**不在** `internal/types` 里——后者只放页面与 API 的 DTO。

所有出站 HTTP 都经过 `initialize.InitEntHttpLog` 安装的 `http_log.NewLoggingRoundTripper`，该函数会**替换全局 `http.DefaultTransport` 与 `http.DefaultClient`**，因此第三方库发起的请求同样被记录。日志写入 `ent_log.HttpLog`，用 `context.WithoutCancel` 保证请求取消后日志仍落库，且整体受 `ENABLE_LOG` 开关控制。

## 数据层

两套彼此独立的 Ent 工程，各自对应一个 SQLite 文件，都是启动时 `Schema.Create` 自动迁移（无版本化 migration 文件），失败即 panic。连接池 `MaxOpenConns` 与 `MaxIdleConns` 均固定为 `1`。

驱动在 `internal/initialize/ent.go` 的 `init()` 中注册 `modernc.org/sqlite`（纯 Go，配合 `CGO_ENABLED=0` 交叉编译）；启动前 `os.MkdirAll("data")`，因此 `data/` 目录不需要预先存在。

### 业务库 `internal/ent` → `data/ent.db`

| 域           | 实体                                                                                                                                                                                                                                              |
|--------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| iKuai        | `ikuai_account`、`ikuai_dns_dns_cache`、`ikuai_dns_dns_cache_total`、`ikuai_homepage_wan_stat`、`ikuai_ipv6_stream`、`ikuai_monitor_app_flow_proto3_list`、`ikuai_monitor_iface_iface_stream`、`ikuai_monitor_lanip`、`ikuai_monitor_system_load` |
| AdGuard Home | `adguardhome_account`、`adguardhome_client_top`、`adguardhome_domain_top`、`adguardhome_daily_stats`、`adguardhome_stats_total`                                                                                                                   |
| SmartDNS     | `smart_dns_account`、`smart_dns_client_top`、`smart_dns_domain_top`、`smartdns_daily_stats`、`smartdns_stats_total`                                                                                                                               |
| 原始指标     | `monitor_metric_raw`（小时/分钟级原始采集，`CalcJob` 的输入）                                                                                                                                                                                     |

### 日志库 `internal/ent_log` → `data/ent_log.db`

单实体 `HttpLog`（表 `http_log`），存 HTTP 请求日志。整库由 `LOG_DB_ENABLE` 控制，默认 `false` 即不创建。

### 生成方式

`cmd/ent/main.go` 是代码生成入口（不是可运行的服务），用 `entc.Generate` 输出到 `./internal/ent`，可通过参数切换目标为 `ent_log`。启用的特性包括 NamedEdges、Modifier、ExecQuery、Upsert，以及 `internal/ent/template/*.tmpl` 提供的自定义模板，生成 `aggregate`、`order_by`、`pagination`、`to_map`、`query_gorm_compat`、`where_if` 等扩展文件。

手写的只有 `internal/ent/schema/` 与 `internal/ent_log/schema/`（含 `schemahook` / `schemamixin` / `schemavalidate`）。`make ent` 目标只负责 `ent new` 脚手架，不跑完整 codegen。

## 日志体系

六条互不干扰的 slog 通道，每条写独立文件，由 lumberjack 轮转。装配在 [internal/initialize/slog.go](../internal/initialize/slog.go)，文件名规则是 `<前缀>_backend.log`：

| 初始化函数       | 全局变量        | 前缀 → 文件           | 附加注入                                           |
|------------------|-----------------|-----------------------|----------------------------------------------------|
| `InitSLog`       | `GvaSlog`       | `slog_backend.log`    | 兼设 `slog` 默认 logger 与默认 context             |
| `InitEntSLog`    | `GvaEntSlog`    | `ent_backend.log`     | —                                                  |
| `InitEntLogSLog` | `GvaEntLogSlog` | `ent_log_backend.log` | —                                                  |
| `InitGinSLog`    | `GvaGinSlog`    | `gin_backend.log`     | `handlers.InjectLogger`、`gin_helper.InjectLogger` |
| `InitGocronSLog` | `GvaGocronSlog` | `gocron_backend.log`  | `core.InjectLogger`                                |
| `InitHttpSLog`   | `GvaHttpSlog`   | `http_backend.log`    | —                                                  |

轮转参数按 `global.Version` 分档，而非按环境变量：

|                          | dev（`Version == "dev"`） | 正式版      |
|--------------------------|---------------------------|-------------|
| `MaxSize`                | 3 MB                      | 2 MB        |
| `MaxAge`                 | 1 天                      | 15 天       |
| `MaxBackups`             | 5                         | 150         |
| `Compress` / `LocalTime` | true / true               | true / true |

日志级别由 `DEBUG` 决定（Debug 或 Info），行号输出恒关闭。`EnsureDefaultSLog` 只做 nil 兜底，不覆盖已初始化的 logger。

依赖注入统一走 `global` 包 + 各包的 `Inject*` 函数，没有 DI 容器；`InitSLog` 有 `sync.Once` 保护，其余 `Init*` 没有重复调用保护。

时区在 `internal/initialize/time.go` 的 `init()` 中处理：Windows 下强制 `Asia/Shanghai`，carbon 设为上海时区与 `zh-CN` 语言，并导入 `time/tzdata` 保证精简镜像里有时区库。

## 渲染模型

不是 SPA。页面由 Go `html/template` 服务端渲染，交互靠 HTMX + idiomorph 做局部替换，样式是 TailwindCSS 4 + daisyUI 编译出的单个 `style.css`。

- **模板位置**：`cmd/backend/views/<页面>/index.html` 加 `layouts/base.html` 与 `components/{menu,pagination}.html`。当前页面目录：`account`、`monitor-apps`、`monitor-devices`、`monitor-dns`、`monitor-load`、`monitor-smartdns`、`monitor-smartdns-analysis`、`monitor-adguardhome`、`monitor-adguardhome-analysis`。
- **加载方式**：`resource.go:488` 的 `loadTemplates` 与 `resource.go:629` 的 `loadTemplatesFS`（multitemplate 预编译渲染器）仍然存在，但两处 `m.engine.HTMLRender = ...` 挂载调用（`resource.go:474`、`resource.go:478`）已被注释，该渲染器不生效。实际渲染发生在 [internal/handlers/render.go](../internal/handlers/render.go) 的泛型 `renderTemplate`——**每次请求动态 `ParseFiles` / `ParseFS`**，并为 HTMX 片段计算指纹 ETag，命中则返回 204。这是"改模板不用重启"的代价，也是每次请求的解析开销来源。
- **静态资源**：dev 模式读磁盘 `cmd/backend/static`，正式构建读 embed 的 `static`。`resource.go` 同时注册约 40 个模板函数与 `EnumRegistry`，其中 `getEsaIdentity` / `getEsaSceneId` 把 `ESA_IDENTITY` / `ESA_SCENE_ID` 注入 `layouts/base.html` 供验证码使用。
- **数据契约**：`internal/types` 定义 `APIResponse{code,message,data}` 与泛型 `BasePageData[T]`（`Context` / `ActiveMenu` / `Title` / `Data` / `CurrentPath`）；各监控页有独立的 `*Request` / `*Response`，直接引用 `*ent` 实体，组合 `CommonPageRequest/Response` 分页与 `TaskInfoResponse`。

前端源码在 `cmd/frontend`：`css/input.css` 经 `build.sh` 调 `tailwindcss -i ... -o ../backend/static/css/style.css --minify`（`dev.sh` 是同一命令的 `--watch`），并把 `node_modules` 里的 htmx、idiomorph 拷到 `cmd/backend/static/libs`。包管理用 pnpm；测试是 Vitest + happy-dom 针对 `static/js` 浏览器全局脚本，`vitest.config.mts` 把 root 上移到 `cmd/` 以便覆盖包外源码。没有 vite/webpack 应用打包步骤。

## 优雅关闭

SIGINT 或 SIGTERM 触发 `waitForShutdown()`，进入 `sync.Once` 保护的 `gracefulShutdown()`，总超时 30s（`context.WithTimeout`）：

```text
mixedMgr.Stop(ctx)          Shutdown 外层 http.Server
  → initialize.CloseGoCron      停止调度器
  → initialize.CloseEntDb       关闭业务库
  → initialize.CloseEntLogDb    关闭日志库
```

两点实现现状值得注意：

- 关闭路径重新调用 `gin_server.NewManager(global.GvaGinSlog, gin_server.Config{})` 和 `NewMixedServerManager(...)`，看起来像在关闭时新建服务，实际因为两个 `sync.Once` 单例，返回的仍是启动时的实例，传入的空 `Config{}` 被忽略。这个写法能工作，但读起来有误导性。
- `mixedMgr.Stop(ctx)` 用 `go` 派发且没有任何 Wait，主流程立刻继续关数据库和调度器。正在处理中的请求不保证在 30s 窗口内排空。

`initialize.MigrateOldData`（`ent.go` 底部约 330 行）与 `main.go` 中对应的调用均已整体注释，旧数据迁移当前是死代码。

## 生成代码与产物边界

| 路径                                               | 性质                                                   | 能否手工编辑                     |
|----------------------------------------------------|--------------------------------------------------------|----------------------------------|
| `internal/ent/**`（除 `schema/`）                  | `cmd/ent` 生成                                         | 不能，改 `schema/` 后重新生成    |
| `internal/ent_log/**`（除 `schema/`）              | 同上                                                   | 不能                             |
| `internal/{ent,ent_log}/schema/`                   | 手写                                                   | 可以                             |
| `cmd/backend/views/`                               | 手写，且**已提交**（embed 需要）                       | 可以                             |
| `cmd/backend/static/`                              | `cmd/frontend/build.sh` 生成，**已提交**（embed 需要） | 不要手改，改前端源文件后重新构建 |
| `cmd/frontend/coverage/`、`*.out`、`*.html` 覆盖率 | Vitest / go test 产物                                  | 已 gitignore                     |
| `data/`、`logs/`、`temp/`、`bin/`                  | 运行时与构建产物                                       | 已 gitignore                     |
| `tests/`                                           | 打真实设备（如 `http://10.0.0.3/`）的手工测试          | 已 gitignore，CI 不执行          |

`.gitignore` 还排除了 `internal/helper/**/*_test.go`——helper 下的单测不进版本库，这是覆盖率报告里 Go 侧统计口径需要减去这些文件的原因。仓库内实际的自动化测试位于 `internal/gin_middleware`、`internal/types/types_test.go`、`internal/helper/*/client_test.go`（后者的文件不被提交）以及前端的 `cmd/frontend/test/*.test.ts`。

## 访问控制与安全边界

**面板本身没有任何鉴权。** `internal/gin_middleware` 只有 `content_type` / `cors` / `gzip` / `recovery` / `request_id` 五个中间件，没有认证或授权；`router.go` 里注册的全部路由——包括写入类接口——都是公开的。

唯一的"门"是阿里云 ESA 验证码，而它在架构上是**模板层遮罩，不是请求拦截**：`resource.go:56` 的 `getEsaIdentity` 返回空串（`ESA_IDENTITY` 未设置，或 `site_trusted` Cookie 不为 `ok`）时，`layouts/base.html:18` 干脆不渲染遮罩；即使渲染，页面 HTML 与全部数据也已在服务端组装完成并随响应返回，遮罩只挡浏览器视口。所以直接 `curl http://<host>/monitor/devices` 能拿到全部数据，`POST /account/:service/add`、`DELETE /account/:service/:id` 同样无防护。端点级细节见 [HTTP API 参考 › ESA 验证码](api.md#esa-验证码)。

三条放大风险的既成事实：

- 上游设备的管理员凭据以 `base_url` / `username` / `password` 明文存在 `ikuai_account`、`smart_dns_account`、`adguardhome_account` 表中，任何能访问端口的人都能读取或替换。
- `StartSyncIkuaiOr5MinuteDetection` 会对路由器执行停用/启用 LAN 口的**写操作**，凭据一旦被换走即等于拿到路由器控制权。
- 传输全程明文：`ListenAndServe`，代码里没有 TLS 配置，h2c 是**非加密** HTTP/2。

部署结论：只放在受信内网。需要对外时必须自行在反向代理上补 TLS 与认证——`IdleTimeout: 120s` 的注释里"≥ Nginx `proxy_read_timeout`"也说明作者的预设就是前面挂一层反代，反代样例见[部署指南 › 反向代理](deployment.md#反向代理)。给面板建独立的路由器账号是稳妥做法：读取类采集照常工作，只有 `StartSyncIkuaiOr5MinuteDetection` 真触发 IPv6 自愈时那次停用/启用会失败并记错误日志。不要把 `ESA_IDENTITY` / `site_trusted` 当访问控制。

## 数据保留与容量

清理**不在** `internal/core`，而是挂在 Ent 的 Data Hook 上：`internal/ent/schema/schemahook/monitormetricraw.go` 与 `internal/ent_log/schema/schemahook/httplog.go` 各注册一个 `hook.On(..., OpCreate)`，在创建成功后顺带删除过期行——`monitor_metric_raw` 保留 7 天（`AddDate(0, 0, -7)`），`http_log` 保留 12 小时（`Add(-12 * time.Hour)`）。两条都用 `ttlcache`（30 分钟 TTL）做节流键 + `singleflight` 合并，所以清理约每 30 分钟随写入触发一次。注意 `cleanupSf.Do` 是**同步**调用：被触发的那一次 `Create` 会在请求路径里等删除跑完，而不是丢给后台 goroutine。

架构上需要留意的三点：

- **只有这两张表会收缩**，业务表（日统计、Top、账号）没有时间维度清理，按"账号数 × 自然键数量"缓慢累积。字段语义与逐表生命周期见[数据模型 › 数据生命周期与清理](data-model.md#数据生命周期与清理)。
- **`monitor_metric_raw` 的 7 天窗口是 `CalcDeltaFromRaw` 的可用边界**：水位差计算依赖原始计数器序列，超过 7 天的历史断档后无法重算派生指标。
- **两个库的连接池都固定 `SetMaxOpenConns(1)` / `SetMaxIdleConns(1)`**（`internal/initialize/ent.go:43`、`ent.go:156`），采集任务与 Web 请求共用同一连接、彼此串行。数据量上来后页面响应会被正在执行的采集拖慢，这也是 `core.MaxConcurrent` 保持 `1` 的合理背景。开发机上 `data/ent.db` 已 180 MB；`data/ent_log.db` 常态为 0 字节，因为 `LOG_DB_ENABLE` 默认 `false`、日志库根本不创建。

## 相关文档

本文只讲运行时结构与分层。以下主题由专题文档负责，避免两处维护：

- 表字段语义、Mixin、写入/读取关系、已知不一致点 → [数据模型](data-model.md)
- 全部端点、查询参数、HTMX 响应头、响应 DTO → [HTTP API 参考](api.md)
- Makefile 目标、前端资源流水线、Ent 代码生成、改动路径、CNB 与 GitHub 流水线现状 → [开发指南](development.md)
- 裸机与 Docker 部署、反代配置、升级与发布 → [部署指南](deployment.md)
- 覆盖率口径 → [Go](coverage-go.md) · [前端](coverage-node.md)
