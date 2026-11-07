# HTTP API 参考

本文描述全部 HTTP 端点的参数、响应与中间件行为，用于前端联调或外部对接。页面端点输出 HTML（服务端模板渲染），JSON 端点集中在账号管理、任务信息与验证码。

- [通用约定](#通用约定)
- [分页与公共查询参数](#分页与公共查询参数)
- [监控页面（8 个）](#监控页面8-个)
- [HTMX 行为](#htmx-行为)
- [账号管理](#账号管理)
- [任务信息](#任务信息)
- [ESA 验证码](#esa-验证码)
- [应用图标代理](#应用图标代理)
- [静态资源与 404](#静态资源与-404)
- [响应 DTO 附录](#响应-dto-附录)

## 通用约定

- **监听**：`SERVER_ADDR`（默认 `0.0.0.0:8080`），单端口同时支持 HTTP/1.1、HTTP/2 与 h2c。`ProtoMajor == 2` 且 `Content-Type` 为 `application/grpc` 的请求进入预留的空分支，**不会得到任何响应**。
- **全局中间件**（`internal/gin_server/server.go`，按实际挂载顺序）：`gin.Logger` → `RecoveryMiddleware`（panic 转 500 空 body）→ `RequestIDMiddleware` → `CORSMiddleware` → `GzipMiddleware`。页面与账号路由随后再挂 `ContentTypeMiddleware`。
- **请求 ID**：`gin-contrib/requestid`。读取请求头 `X-Request-ID`，缺省生成 UUID v4；响应头总是回写 `X-Request-ID`。
- **CORS**：放行所有 Origin（`AllowOriginFunc` 恒 true）、`AllowCredentials: true`、`MaxAge: 86400`；允许方法 `GET, POST, PUT, PATCH, DELETE, OPTIONS`；允许请求头 `Content-Type, Authorization, Cookie, mcp-protocol-version, Captcha-Verify-Param, HX-If-Match, HX-Request, HX-Target`。
- **压缩**：`gin-contrib/gzip`，`DefaultCompression`；请求路径以 `.svg` 结尾的不压缩。
- **Content-Type 预置**：`ContentTypeMiddleware` 按路径预置响应头——`/captcha`、`/captcha/verify` 及 `/account`、`/task-info` 前缀为 `application/json; charset=utf-8`，其余（监控页面、`/icons/...`）为 `text/html; charset=utf-8`。handler 内 `c.JSON` / `c.String` / `c.DataFromReader` 会覆盖预置值。
- **错误响应风格**：参数绑定失败或数据库查询失败统一返回 `500` + `text/plain` 的原始错误文本（`err.Error()`），不是结构化 JSON；账号接口的参数错误为 `400` + `text/plain`。前端依赖状态码而非 body 格式。

## 分页与公共查询参数

所有监控页面共用一套查询参数，解析在 `internal/helper/gin_helper/gin_param.go` 的 `BindQueryWithDefaults`：

| 参数         | 类型   | 默认     | 说明                                                                             |
|--------------|--------|----------|----------------------------------------------------------------------------------|
| `page`       | int64  | `1`      | ent 分页层 clamp：`<1` 按 1 处理                                                 |
| `page_size`  | int64  | `50`     | ent 分页层 clamp：`<1` 按 20、`>1000` 按 1000                                    |
| `account_id` | uint64 | `0`      | `0` 表示全部账号；账号数 > 1 时走 SQL 聚合（`GROUP BY` + `SUM`），否则单账号直查 |
| `tab`        | string | `client` | 仅两个深度分析页使用，有效值 `client` / `domain`，其他值返回空列表               |

两个细节：

- 类型不合法（如 `page=abc`）直接 `500`，不是 400。
- 当绑定后的 `page_size <= 50` 且存在 Cookie `pref_page_size`（可解析为 >0 的整数）时，用 Cookie 值覆盖 `page_size`——这是页面“每页数量”选择的持久化机制，helper 层无上限校验，仅靠 ent 层 1000 的硬上限兜底。

## 监控页面（8 个）

全部为 `GET`，走同一套渲染管线（`handlers/render.go` 的 `renderTemplate`）：

| 路径                               | 页面标题             | 数据来源任务 | 列表默认排序字段             |
|------------------------------------|----------------------|--------------|------------------------------|
| `/`、`/dashboard`、`/monitor/apps` | 应用流量监控         | 5Minute      | `total_api_value` 倒序       |
| `/monitor/dns`                     | 爱快 DNS 审计        | 5Minute      | `date` 倒序                  |
| `/monitor/devices`                 | 终端监控             | 3Minute      | `today_total_api_value` 倒序 |
| `/monitor/load`                    | 系统负载监控         | 15Minute     | `date` 倒序                  |
| `/monitor/smartdns`                | SmartDNS DNS 审计    | 5Minute      | `date` 倒序                  |
| `/monitor/smartdns/analysis`       | SmartDNS 深度分析    | 5Minute      | `count_api_value` 倒序       |
| `/monitor/adguardhome`             | AdGuardHome DNS 审计 | 5Minute      | `date` 倒序                  |
| `/monitor/adguardhome/analysis`    | AdGuardHome 深度分析 | 5Minute      | `count_api_value` 倒序       |

三个路径（`/`、`/dashboard`、`/monitor/apps`）注册的是同一个 handler。

响应差异：

- **浏览器请求**（无 `HX-Request: true` 头）：`200` + 完整 HTML（`layouts/base.html` 包裹）。
- **HTMX 请求**：`200` + 仅 `content` 模板块片段，详见下节。
- **查询失败 / 模板解析失败**：`500` + `text/plain`。

各页面响应中的业务数据（传给模板的 DTO，定义在 `internal/types`）：

- 应用流量：`Accounts`（账号列表）、`AccountCount`、`CurrentAccountID`、`Apps`（分页）、`TaskInfo`。
- iKuai DNS 审计：`TotalDnsQueryStats`（累计）、`TodayDnsQueryStats`（**字段存在但当前恒为空**，未实现填充）、`DailyDnsQueryStats`（按日分页）。
- 终端监控：`Devices`（分页）。
- 系统负载：`TodaySystemLoadStats`（当天记录，多账号时 SUM 聚合）、`DailySystemLoadStats`（按日分页）。
- SmartDNS / AdGuardHome 审计：结构与 iKuai DNS 审计对应（`StatsTotal` + `DailyStats`），`TodayDnsQueryStats` 同样恒为空。
- 深度分析：`ActiveTab`、`ClientTops`、`DomainTops`、`MaxCount`（柱状图归一化用）、`Devices`（`tab=client` 时按客户端 IP 反查 iKuai 终端表回填设备信息）。

## HTMX 行为

页面端点对 HTMX 的支持（`HX-Request: true` 精确匹配该头值为字符串 `"true"`）：

| 机制     | 说明                                                                                                                                                |
|----------|-----------------------------------------------------------------------------------------------------------------------------------------------------|
| 局部渲染 | 只渲染 `content` 块，不套 `base.html`                                                                                                               |
| 菜单同步 | 响应头 `HX-Trigger: {"updateMenu": "<activeMenu>"}`，前端据此高亮菜单                                                                               |
| 内容指纹 | 每次响应带 `HX-Content-Sig: <md5>`，指纹来自 `{ActiveMenu, Title, Data, CurrentPathWithQuery}` 的 JSON                                              |
| 幂等去重 | 请求头 `HX-If-Match` 等于当前指纹时返回 **`204 No Content`**（无 body、无附加头）；客户端把上次响应的 `HX-Content-Sig` 作为下次请求的 `HX-If-Match` |

指纹在服务端每次请求都重新计算（模板也是每次请求动态解析），204 命中意味着数据没有任何变化，前端跳过 DOM 替换。

## 账号管理

| 方法   | 路径                       | 说明       |
|--------|----------------------------|------------|
| GET    | `/account`                 | 账号管理页 |
| POST   | `/account/:service/add`    | 新增账号   |
| POST   | `/account/:service/update` | 修改账号   |
| DELETE | `/account/:service/:id`    | 删除账号   |

`:service` 取值 `ikuai` | `smartdns` | `adguardhome`，未知值返回 `400`。

`GET /account` 接受可选查询参数 `tab`（默认 `ikuai`，未校验取值，用于页面高亮），返回完整 HTML 页面。

`POST add` 表单字段（`ShouldBind`）：

| 字段       | 必填 | 说明                |
|------------|------|---------------------|
| `name`     | 是   | 设备名称/备注       |
| `base_url` | 是   | 管理地址            |
| `username` | 否   | 登录用户名          |
| `password` | 否   | 登录密码            |
| `token`    | 否   | 仅 ikuai 服务持久化 |
| `remark`   | 否   | 备注                |

`POST update` 额外要求表单字段 `id`（uint64，必填）。`DELETE /:id` 用数字解析，非法值返回 `400 "无效ID"`。

三个写操作成功时都返回 `200` 空 body + 响应头 **`HX-Trigger: accountChanged`**，前端监听该事件刷新账号列表；失败分别为 `400`（参数/未知服务）与 `500`（数据库错误），`text/plain`。

## 任务信息

`GET /task-info/:name`，`name` 为定时任务名：`3Minute` | `5Minute` | `15Minute`。

- **HTMX 请求**：渲染 `fragments/task-info.html` 片段，返回任务状态 `Status: "Running"`（任务存在）或 `"NotFound"`，附上次/下次执行时间。
- **非 HTMX 请求**：返回 `Status: "Ok"` 的空数据片段。
- 该端点**不走** `renderTemplate` 的指纹与 204 逻辑。

响应数据结构 `TaskInfoResponse`：`last_run_time`、`next_run_time`（time.Time）与 `status`。

## ESA 验证码

两个 JSON 端点，参数只看请求头，不看 body：

| 端点                   | 请求头                 | 成功                                    | 失败                                    |
|------------------------|------------------------|-----------------------------------------|-----------------------------------------|
| `POST /captcha`        | `captcha-verify-param` | `200` `{"code":0,"message":"验证成功"}` | `401` `{"code":1,"message":"验证失败"}` |
| `POST /captcha/verify` | `captcha-verify-param` | 同上，并 `Set-Cookie: site_trusted=ok`  | 同上                                    |

- 成功判定当前只有一条：`captcha-verify-param` 非空即通过（严格校验分支在源码中已被注释）。
- `site_trusted` Cookie：有效期 24 小时（86400 秒）、Path `/`、HttpOnly、非 Secure。
- **整体开关**：模板函数 `getEsaIdentity` 在 `ESA_IDENTITY` 环境变量为空时返回空串，验证码遮罩根本不渲染；Cookie `site_trusted == "ok"` 时放行。
- 页面端点本身不做服务端验证，防刷完全依赖前端遮罩 + 该 Cookie。
- 前端会读取 `/captcha` 响应的 `x-captcha-verify-code` 头传给第二步，但后端当前从不设置该头（恒为空）。

`APIResponse` 的 `code` 只有 `0`（成功）与 `1`（失败）两个取值，`data` 当前所有端点均未填充。

## 应用图标代理

`GET /icons/:appid.png`（`internal/gin_server/router.go`）：

- 回源阿里云 OSS：`https://cloud-statics-files.oss-cn-beijing.aliyuncs.com/images/protocols/v4/<appid>.png`，带 Chrome UA 伪装，上游超时 5 秒。
- 成功：`200`，透传上游 `Content-Type`，`Cache-Control: public, max-age=86400`（24h）。
- 失败：`200` + 内置默认 SVG（`image/svg+xml`），`Cache-Control: public, max-age=3600`（1h）。
- 整个端点套了 `cache.CacheByRequestURI`（进程内内存缓存 1 小时，仅缓存 2xx，singleflight 防击穿），同一 URI 一小时内直接重放缓存响应。
- 已知缺陷：网络错误分支存在对可能为 nil 的 `resp` 解引用，极端情况下会 panic，被 Recovery 中间件转成 `500`。

## 静态资源与 404

- `GET /static/*filepath`：由 `InitResource` 注册的 `StaticFS`。开发模式（`global.Version == "dev"`）读磁盘 `cmd/backend/static`，正式构建读 embed FS。注册先于路由，因此不经过 `ContentTypeMiddleware`，但经过全部 5 个全局中间件。
- 未注册 `NoRoute`，也不开启 `HandleMethodNotAllowed`：不存在的路径或方法统一返回 Gin 默认的 `404` + `text/plain` 的 `404 page not found`。
- 没有 `/ping`、`/healthz` 之类的健康检查端点。

## 响应 DTO 附录

定义在 `internal/types`，供对接方参考：

```go
// JSON 端点统一包装
type APIResponse struct {
    Code    int    `json:"code"`            // 0=成功, 1=失败
    Message string `json:"message"`
    Data    any    `json:"data,omitempty"`  // 当前未使用
}

// 通用分页请求
type CommonPageRequest struct {
    Page     int64 `form:"page" default:"1"`
    PageSize int64 `form:"page_size" default:"50"`
}

// 通用分页响应（仅 SmartDNS / AdGuardHome 审计页的内嵌版本带具体泛型）
type CommonPageResponse[ListT any, FilterT any] struct {
    Filter   FilterT `json:"filter"`
    List     []ListT `json:"list"`
    Page     int64   `json:"page"`
    PageSize int64   `json:"page_size"`
    Total    int64   `json:"total"`
}

// 任务信息
type TaskInfoResponse struct {
    LastRunTime time.Time `json:"last_run_time"`
    NextRunTime time.Time `json:"next_run_time"`
    Status      string    `json:"status"` // "Ok" | "NotFound" | "Running"
}
```

监控页面的 `*Response` 结构直接引用 `*ent` 实体，完整字段见 [数据模型](data-model.md) 与 `internal/types/monitor-*.go`。这些结构主要服务于 HTML 模板渲染，只有内嵌 `CommonPageResponse` 的部分语义上对应 JSON 分页契约。
