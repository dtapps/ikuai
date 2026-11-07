# 数据模型

本文描述两套 Ent 工程的表结构、字段语义、写入与读取方、派生指标的计算方式与数据清理策略。内容以当前 `master` 代码为准。

- [双库总览](#双库总览)
- [公共约定](#公共约定)
- [指标记录模型](#指标记录模型)
- [原始指标表 monitor_metric_raw](#原始指标表-monitor_metric_raw)
- [业务库实体](#业务库实体)
- [日志库实体](#日志库实体)
- [定时任务与表的写入关系](#定时任务与表的写入关系)
- [读取关系](#读取关系)
- [数据生命周期与清理](#数据生命周期与清理)
- [已知的不一致点](#已知的不一致点)

## 双库总览

| 库     | Ent 工程           | SQLite 文件       | 开关            | 内容                                  |
|--------|--------------------|-------------------|-----------------|---------------------------------------|
| 业务库 | `internal/ent`     | `data/ent.db`     | 始终创建        | 账号、各监控域业务表、原始指标表      |
| 日志库 | `internal/ent_log` | `data/ent_log.db` | `LOG_DB_ENABLE` | `http_log` 单表（出站 HTTP 请求日志） |

两库都是 SQLite，启动时 `Schema.Create` 自动迁移（无版本化 migration 文件），连接池 `MaxOpenConns` 与 `MaxIdleConns` 均为 1。驱动为 `modernc.org/sqlite`（纯 Go），配合 `CGO_ENABLED=0` 交叉编译。

## 公共约定

### Mixin

| Mixin                    | 字段                                                                                                          | 使用范围           |
|--------------------------|---------------------------------------------------------------------------------------------------------------|--------------------|
| `schemamixin.AtMixin`    | `created_at`（默认 `time.Now`）、`updated_at`（创建默认、`UpdateDefault` 自动刷新、`Immutable` 禁止手动赋值） | 绝大多数业务表     |
| `schemamixin.AtLogMixin` | 仅 `created_at`                                                                                               | `MonitorMetricRaw` |
| `HttpLog` 无 Mixin       | 内联 `created_at`（注释“请求时间”）                                                                           | 日志库             |

### 其他共性

- **主键**：业务库全部为 `field.Uint64`（`StorageKey("id")`、Positive、Immutable）；日志库 `HttpLog` 为 `field.Int64`。
- **没有唯一索引**。“账号 + 自然键”（如 `account_id + interface`、`account_id + mac + ip_version`、`account_id + date`）只建了普通 Desc 复合索引，去重完全依赖代码里的 upsert 逻辑（先 `First` 查到则 `Update`，否则 `Create`）。
- **枚举只有 3 处**：`ikuai_monitor_lanip.ip_version`（`"4"`/`"6"`）、`monitor_metric_raw.metric_type`、`monitor_metric_raw.sub_type`。
- **日期字段**：日统计表的 `date` 用 `SchemaType` 声明为 date（SQLite 下实际仍按时间存储），默认 `time.Now`、Immutable。
- **敏感字段**：三张账号表的 `password`、`token` 标记 `Sensitive`，Ent 查询时脱敏。

## 指标记录模型

上游接口返回的多是**累计计数器**（如接口总流量、DNS 累计请求数）。项目用两套机制把它变成可画趋势图的增量：

### 机制一：原始表 + 水位差（`CalcDeltaFromRaw`）

写入侧（`core/sync_*.go`）：每次采集先往 `monitor_metric_raw` 插一行原始值，再 upsert 业务表、只刷新 `*_api_value` 与展示字段。

计算侧（`core/calc.go`，5Minute 任务的 `CalcJob` 调用）：泛型函数 `CalcDeltaFromRaw[IFT int64 | float64]` 按账号 + identifier + metric_type + sub_type 查出上次计算时间之后的 raw 行（按时间升序），累加“水位差”：

```text
oldValue > newMax 时：delta += oldValue - newMax；newMax = oldValue
```

计数器回绕或重置时只累计真正的增量。结果写回业务表的 `total_*` 增量字段。

因此业务表的累计类字段都是**四字段一组**：

| 字段                  | 含义                                              |
|-----------------------|---------------------------------------------------|
| `total_xxx`           | 区间增量（`CalcDeltaFromRaw` 的输出，页面展示用） |
| `total_xxx_api_value` | API 最近一次返回的原始累计值                      |
| `total_xxx_last_max`  | 水位（历史最大原始值，用于处理回绕）              |
| `total_xxx_last_time` | 上次计算时间（raw 查询的起点）                    |

首次采集（`last_time` 为零值）直接以 API 值初始化，不产生增量。

**注意**：raw 表是派生指标的唯一真相源。`monitor_metric_raw` 缺一段（比如超过 7 天被清理、或停机一段时间），对应区间的历史曲线就补不回来。

### 机制二：相邻日差值（`*_daily_delta`）

日统计表（`ikuai_dns_dns_cache`、`adguardhome_daily_stats`、`smartdns_daily_stats`、`ikuai_monitor_system_load`）不走 raw 表：写入时查**前一天同表记录**做差，把日增长量写进 `xxx_daily_delta` 字段，允许为负（计数器回退）。

## 原始指标表 monitor_metric_raw

表注释：“指标原始采集数据（小时/分钟级）”。Mixin 为 `AtLogMixin`（仅 `created_at`），无 Edges。

| 字段          | 类型          | 约束            | 注释               |
|---------------|---------------|-----------------|--------------------|
| `id`          | Uint64        | 主键            | 序号               |
| `account_id`  | Uint64        | Positive        | 账号序号           |
| `time`        | Time          | 默认 `time.Now` | 采集时间           |
| `metric_type` | Enum（12 值） | Immutable       | 业务逻辑表名       |
| `sub_type`    | Enum（21 值） | Immutable       | 具体的列名         |
| `identifier`  | String        | NotEmpty        | 唯一标识           |
| `value`       | Float         | 默认 0          | 接口原始值 current |

索引仅一个：`(account_id, identifier, metric_type, sub_type, time)` 复合 Desc 索引，与 `CalcDeltaFromRaw` 的查询条件一一对应。

`metric_type` 枚举（12 个，与 12 个 `Calc*All` 函数一一对应）：

`AdGuardHomeClientTop`、`AdGuardHomeDomainTop`、`AdGuardHomeStatsTotal`、`IkuaiDnsDnsCacheTotal`、`IkuaiHomepageWanStat`、`IkuaiIpv6Stream`、`IkuaiMonitorAppFlowProto3List`、`IkuaiMonitorIfaceIfaceStream`、`IkuaiMonitorLanip`、`SmartDnsClientTop`、`SmartDnsDomainTop`、`SmartDnsStatsTotal`

`sub_type` 枚举（21 个）：`Count`（次数）、`DNSQueries`、`BlockedFiltering`、`ReplacedSafebrowsing`、`ReplacedParental`、`ReplacedSafesearch`、`Hit`、`Miss`、`Request`、`Total`、`TotalUpload`、`TotalDownload`、`TotalUp`、`TotalDown`、`TodayTotal`、`TotalQueryCount`、`BlockQueryCount`、`CacheHitRate`、`CacheNumber`、`CacheMemorySize`、`AvgQueryTime`

`identifier` 的取值因表而异：Top 表用 `client_ip` / `domain` 本身；累计类单行表用账号 ID 字符串；按接口的表用接口名；终端表用 `"<MAC>-<IPVersion>"`；应用流量表用 `"<AppID>-<Proto1>-<Proto2>"`。

## 业务库实体

### 账号表（3 张，结构一致）

| 实体                 | 表名                  | 特有字段                        |
|----------------------|-----------------------|---------------------------------|
| `IkuaiAccount`       | `ikuai_account`       | `token`（Sensitive）、`version` |
| `SmartDnsAccount`    | `smart_dns_account`   | `version`                       |
| `AdGuardHomeAccount` | `adguardhome_account` | `version`                       |

公共字段：`name`（NotEmpty，MaxLen 64）、`base_url`（NotEmpty，MaxLen 256）、`username`、`password`（Sensitive）、`is_online`（默认 false，登录成功/失败时由 sync 任务更新）、`remark`。注意约束差异：`IkuaiAccount` 的 `username`/`password` 是 `Optional`（iKuai 支持 token 登录），SmartDNS 与 AdGuardHome 的是 `NotEmpty`。账号的增删改走 `/account` 页面接口（见 [API 参考](api.md)），不在环境变量里。

每张账号表对其业务子表都有 `OnDelete: Cascade` 的一对多 Edge：删账号会级联删掉该账号的所有采集数据。

### iKuai 域（9 张）

| 实体                            | 表名                                 | 粒度           | 写入任务 | 读取页面                 |
|---------------------------------|--------------------------------------|----------------|----------|--------------------------|
| `IkuaiMonitorLanip`             | `ikuai_monitor_lanip`                | 每终端一行     | 3m       | 终端监控、两个深度分析页 |
| `IkuaiMonitorAppFlowProto3List` | `ikuai_monitor_app_flow_proto3_list` | 每应用一行     | 5m       | 应用流量首页             |
| `IkuaiDnsDnsCache`              | `ikuai_dns_dns_cache`                | 每日一行       | 5m       | iKuai DNS 审计           |
| `IkuaiDnsDnsCacheTotal`         | `ikuai_dns_dns_cache_total`          | 每账号一行     | 5m       | iKuai DNS 审计           |
| `IkuaiHomepageWanStat`          | `ikuai_homepage_wan_stat`            | 每接口一行     | 15m      | （尚无页面读取）         |
| `IkuaiMonitorIfaceIfaceStream`  | `ikuai_monitor_iface_iface_stream`   | 每线路一行     | 15m      | （尚无页面读取）         |
| `IkuaiIpv6Stream`               | `ikuai_ipv6_stream`                  | 每线路一行     | 15m      | （尚无页面读取）         |
| `IkuaiMonitorSystemLoad`        | `ikuai_monitor_system_load`          | 每账号每日一行 | 15m      | 系统负载                 |
| `IkuaiAccount`                  | `ikuai_account`                      | —              | 手工     | 全部页面                 |

要点：

- **`IkuaiMonitorLanip`**（终端监控）：自然键为 `(account_id, mac, ip_version)`。`ip_version` 是 `field.Enum("4","6")`。除累计上行/下行两组四字段外，还有 `today_total` 今日累计组，以及 `termname`、`interface`（连接方式）、`uptime`、`logout_time`、`client_type/typeid/vendor/model` 等终端属性。深度分析页用 `ip_addr`/`link_addr` 反查这张表来回填 DNS 客户端对应的设备信息。
- **`IkuaiMonitorAppFlowProto3List`**（行为洞察协议列表）：自然键为 `(appid, proto1_id, proto2_id)`，含上行/下行/合计三组四字段。`proto1_id`/`proto2_id` 列实际存的是 API 返回的协议名，`proto1_name`/`proto2_name` 存协议映射后的应用名称——写 raw 与读 raw 用的拼接串两端一致，但列名语义容易误读。
- **`IkuaiMonitorSystemLoad`**（负载监控）：按“账号 + 日期”每日一行的聚合表，字段为 `rx_packages`/`tx_packages`/`total_packages`、`max_upload`/`max_download`、`conn_num`、`on_terminal` 及各自的 `*_daily_delta`。15 分钟任务分三路写入（连接数、在线终端、速率统计），全部走相邻日差值机制，不经 raw 表。

### SmartDNS 域（5 张）

| 实体                 | 表名                   | 说明                                                                                                                                      |
|----------------------|------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `SmartDnsClientTop`  | `smart_dns_client_top` | 客户端 Top：`client_ip` + `count` 四字段组                                                                                                |
| `SmartDnsDomainTop`  | `smart_dns_domain_top` | 域名 Top：`domain` + `count` 四字段组                                                                                                     |
| `SmartDnsDailyStats` | `smartdns_daily_stats` | 日统计：`query_count` 及日增量（注意表名无下划线前缀）                                                                                    |
| `SmartDnsStatsTotal` | `smartdns_stats_total` | 累计：`total_query_count`、`block_query_count`、`cache_hit_rate`（Float）、`cache_number`、`cache_memory_size`、`avg_query_time`（Float） |

数据来源：Top 与日统计来自 SmartDNS HTTP API；`SmartDnsStatsTotal` 来自 WebSocket（`wss://<host>/api/stats/metrics`，`FetchMetrics`）。

### AdGuard Home 域（5 张）

| 实体                    | 表名                      | 说明                                                                                                                    |
|-------------------------|---------------------------|-------------------------------------------------------------------------------------------------------------------------|
| `AdGuardHomeClientTop`  | `adguardhome_client_top`  | 客户端 Top：`client_ip` + `count` 四字段组                                                                              |
| `AdGuardHomeDomainTop`  | `adguardhome_domain_top`  | 域名 Top：`domain` + `count` 四字段组                                                                                   |
| `AdGuardHomeDailyStats` | `adguardhome_daily_stats` | 日统计：`dns_queries`、`blocked_filtering`、`replaced_safebrowsing`、`replaced_parental` 及各自日增量（相邻日差值机制） |
| `AdGuardHomeStatsTotal` | `adguardhome_stats_total` | 累计：上述四项加 `replaced_safesearch` 共五组四字段                                                                     |

AdGuard Home 的同步会按 `time.Now()` 反推最近 90 天逐日补日统计数据。

## 日志库实体

单表 `HttpLog`（`http_log`，注释“http 请求日志”）：

| 字段               | 类型               | 注释                    |
|--------------------|--------------------|-------------------------|
| `id`               | Int64              | 请求日志序号            |
| `hostname`         | String             | 主机名                  |
| `method`           | String             | 请求方法                |
| `url`              | String             | 请求 URL                |
| `request_headers`  | JSON               | 请求头                  |
| `request_body`     | JSON               | 请求体                  |
| `status_code`      | Int                | 状态码                  |
| `response_headers` | JSON               | 响应头                  |
| `response_body`    | JSON               | 响应体                  |
| `elapse_time`      | Int64              | 耗时，单位：毫秒        |
| `is_error`         | Bool（默认 false） | 是否出错（如 5xx、4xx） |
| `created_at`       | Time               | 请求时间                |
| `go_version`       | String             | Go 版本                 |
| `plugin_version`   | String             | 插件版本                |

索引：`hostname`、`method`、`url`、`status_code`（普通）与 `created_at`（Desc）。

写入方是 `initialize.InitEntHttpLog` 安装的 `http_log.NewLoggingRoundTripper`，它会替换全局 `http.DefaultTransport` 与 `http.DefaultClient`，因此第三方库发起的请求同样被记录；写入用 `context.WithoutCancel` 保证请求取消后日志仍落库。整库受 `LOG_DB_ENABLE` 开关控制。没有 handler 读取这张表。

## 定时任务与表的写入关系

| 任务       | 写入的表                                                                                                                                                                                                                                                                                                                                                                                                           |
|------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `3Minute`  | `ikuai_monitor_lanip`（+ raw）                                                                                                                                                                                                                                                                                                                                                                                     |
| `5Minute`  | `ikuai_monitor_app_flow_proto3_list`（+ raw）、`ikuai_dns_dns_cache`、`ikuai_dns_dns_cache_total`（+ raw）、`smart_dns_client_top`（+ raw）、`smart_dns_domain_top`（+ raw）、`smartdns_daily_stats`、`smartdns_stats_total`（+ raw）、`adguardhome_client_top`（+ raw）、`adguardhome_domain_top`（+ raw）、`adguardhome_daily_stats`、`adguardhome_stats_total`（+ raw）；随后 `CalcJob` 补算全部 `total_*` 增量 |
| `15Minute` | `ikuai_homepage_wan_stat`（+ raw）、`ikuai_monitor_iface_iface_stream`（+ raw）、`ikuai_ipv6_stream`（+ raw）、`ikuai_monitor_system_load`（相邻日差值）                                                                                                                                                                                                                                                           |
| 登录时     | 三张账号表的 `is_online`                                                                                                                                                                                                                                                                                                                                                                                           |

另外 `5Minute` 任务里的 `StartSyncIkuaiOr5MinuteDetection` 只做 IPv6 LAN 探测自愈，不写任何实体。

## 读取关系

| 页面（Handler）                                      | 读取的实体                                                                                            |
|------------------------------------------------------|-------------------------------------------------------------------------------------------------------|
| 应用流量 `/monitor/apps`                             | `IkuaiAccount`、`IkuaiMonitorAppFlowProto3List`                                                       |
| iKuai DNS 审计 `/monitor/dns`                        | `IkuaiAccount`、`IkuaiDnsDnsCacheTotal`、`IkuaiDnsDnsCache`                                           |
| 终端监控 `/monitor/devices`                          | `IkuaiAccount`、`IkuaiMonitorLanip`                                                                   |
| 系统负载 `/monitor/load`                             | `IkuaiAccount`、`IkuaiMonitorSystemLoad`                                                              |
| SmartDNS 审计 `/monitor/smartdns`                    | `SmartDnsAccount`、`SmartDnsStatsTotal`、`SmartDnsDailyStats`                                         |
| SmartDNS 深度分析 `/monitor/smartdns/analysis`       | `SmartDnsAccount`、`SmartDnsClientTop`、`SmartDnsDomainTop`、`IkuaiMonitorLanip`（反查设备）          |
| AdGuardHome 审计 `/monitor/adguardhome`              | `AdGuardHomeAccount`、`AdGuardHomeStatsTotal`、`AdGuardHomeDailyStats`                                |
| AdGuardHome 深度分析 `/monitor/adguardhome/analysis` | `AdGuardHomeAccount`、`AdGuardHomeClientTop`、`AdGuardHomeDomainTop`、`IkuaiMonitorLanip`（反查设备） |
| 账号管理 `/account`                                  | 三张账号表（读写）                                                                                    |

`ikuai_homepage_wan_stat`、`ikuai_monitor_iface_iface_stream`、`ikuai_ipv6_stream` 三张表目前只写不读，是为后续 WAN/线路页面预留的数据。

## 数据生命周期与清理

清理通过 Ent 的 Data Hook 在 `Create` 成功后触发，并用 ttlcache（TTL 30 分钟、`DisableTouchOnHit`）+ singleflight 做节流锁，避免每次插入都跑一遍删除。`cleanupSf.Do` 是同步调用，被触发的那一次 `Create` 会等删除跑完：

| 表                   | 保留策略             | Hook 位置                                            |
|----------------------|----------------------|------------------------------------------------------|
| `monitor_metric_raw` | 删除 7 天前的记录    | `internal/ent/schema/schemahook/monitormetricraw.go` |
| `http_log`           | 删除 12 小时前的记录 | `internal/ent_log/schema/schemahook/httplog.go`      |

业务表本身不做时间清理：日统计、Top、账号表的数据会无限增长（量级为“账号数 × 自然键数量”，通常很小）。SQLite 库文件整体受 DSN 里的 `_pragma=journal_mode(WAL)` 与 `_pragma=busy_timeout=5000` 控制；没有 `VACUUM` 调度，删行不回收文件空间。

## 已知的不一致点

以下是源码中真实存在、阅读时容易踩坑的地方，改动相关代码前值得知道：

1. **表名前缀不统一**：SmartDNS 域里 `smart_dns_account` / `smart_dns_client_top` / `smart_dns_domain_top` 与 `smartdns_daily_stats` / `smartdns_stats_total` 两种前缀并存。
2. **主键类型不统一**：业务库 `Uint64`，`HttpLog` 为 `Int64`。
3. **`AtMixin.updated_at` 同时是 `Immutable()` 与 `UpdateDefault(time.Now)`**：自动刷新但禁止手动赋值的特殊写法。
4. **`IkuaiMonitorSystemLoad` 的 `total_packages`、`conn_num`、`on_terminal` 三个字段**只有 `Comment` 没有 `entsql.WithComments(true)` 注解，迁移建表时注释不会写入数据库。
5. **应用流量表的 identifier 拼接**：Sync 写 raw 用 API 的 `Proto1Name`/`Proto2Name`（被存进 `proto1_id`/`proto2_id` 列），Calc 用实体列拼回同一串——两端一致，但列名有误导性（详见上文 iKuai 域要点）。
6. **`core/monitor_system_load.go` 是空文件**（仅 `package core`），实际写入逻辑在 `monitor_system_conn_num.go`、`monitor_system_on_terminal.go`、`monitor_system_rate_stat.go` 三个文件。
7. **没有任何唯一索引**：并发或异常情况下 upsert 理论上可能产生重复自然键行，目前依赖采集任务 `MaxConcurrent = 1` 的串行化来规避。
