-- AdGuardHome账号
CREATE TABLE IF NOT EXISTS adguardhome_account (
    -- 序号
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 设备名称/备注，如：总部-电信, 分店-联通
    name       TEXT NOT NULL,
    -- 管理地址，如 http://192.168.1.1 或 https://adguardhome.example.com
    base_url   TEXT NOT NULL,
    -- 登录用户名
    username   TEXT NOT NULL,
    -- 登录密码
    password   TEXT NOT NULL,
    -- 版本
    version    TEXT,
    -- 是否在线
    is_online  INTEGER DEFAULT 0,
    -- 备注
    remark     TEXT
);

-- AdGuardHome 客户端Top
CREATE TABLE IF NOT EXISTS adguardhome_client_top (
    -- 序号
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id        INTEGER NOT NULL,
    -- 客户端IP
    client_ip         TEXT NOT NULL,
    -- 次数
    count             INTEGER DEFAULT 0,
    -- 次数（API返回值）
    count_api_value   INTEGER DEFAULT 0,
    -- 次数（历史最大值）
    count_last_max    INTEGER DEFAULT 0,
    -- 次数（上次计算时间）
    count_last_time   DATETIME,
    -- 创建时间
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_adguardhome_client_top_created_at    ON adguardhome_client_top(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_client_top_account_id    ON adguardhome_client_top(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_client_top_client_ip     ON adguardhome_client_top(client_ip DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_client_top_account_ip    ON adguardhome_client_top(account_id DESC, client_ip DESC);

-- AdGuardHome 域名Top
CREATE TABLE IF NOT EXISTS adguardhome_domain_top (
    -- 序号
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id        INTEGER NOT NULL,
    -- 域名
    domain            TEXT NOT NULL,
    -- 次数
    count             INTEGER DEFAULT 0,
    -- 次数（API返回值）
    count_api_value   INTEGER DEFAULT 0,
    -- 次数（历史最大值）
    count_last_max    INTEGER DEFAULT 0,
    -- 次数（上次计算时间）
    count_last_time   DATETIME,
    -- 创建时间
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_adguardhome_domain_top_created_at    ON adguardhome_domain_top(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_domain_top_account_id    ON adguardhome_domain_top(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_domain_top_domain        ON adguardhome_domain_top(domain DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_domain_top_account_domain ON adguardhome_domain_top(account_id DESC, domain DESC);

-- AdGuardHome 日统计次数
CREATE TABLE IF NOT EXISTS adguardhome_daily_stats (
    -- 序号
    id                                INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                        INTEGER NOT NULL,
    -- 日期
    date                              date NOT NULL DEFAULT CURRENT_DATE,
    -- DNS 查询
    dns_queries                       INTEGER DEFAULT 0,
    -- DNS 查询（日增长量；相比前一天的 dns_queries 变化，可为负）
    dns_queries_daily_delta           INTEGER DEFAULT 0,
    -- 已被过滤器拦截
    blocked_filtering                 INTEGER DEFAULT 0,
    -- 已被过滤器拦截（日增长量；相比前一天的 blocked_filtering 变化，可为负）
    blocked_filtering_daily_delta     INTEGER DEFAULT 0,
    -- 被拦截的恶意/钓鱼网站
    replaced_safebrowsing             INTEGER DEFAULT 0,
    -- 被拦截的恶意/钓鱼网站（日增长量；相比前一天的 replaced_safebrowsing 变化，可为负）
    replaced_safebrowsing_daily_delta INTEGER DEFAULT 0,
    -- 被拦截的成人网站
    replaced_parental                 INTEGER DEFAULT 0,
    -- 被拦截的成人网站（日增长量；相比前一天的 replaced_parental 变化，可为负）
    replaced_parental_daily_delta     INTEGER DEFAULT 0,
    -- 创建时间
    created_at                        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_adguardhome_daily_stats_created_at  ON adguardhome_daily_stats(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_daily_stats_account_id  ON adguardhome_daily_stats(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_daily_stats_date        ON adguardhome_daily_stats(date DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_daily_stats_account_date ON adguardhome_daily_stats(account_id DESC, date DESC);

-- AdGuardHome 统计总次数
CREATE TABLE IF NOT EXISTS adguardhome_stats_total (
    -- 序号
    id                                  INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                          INTEGER NOT NULL,
    -- DNS 查询
    dns_queries                         INTEGER DEFAULT 0,
    -- DNS 查询（API返回值）
    dns_queries_api_value               INTEGER DEFAULT 0,
    -- DNS 查询（历史最大值）
    dns_queries_last_max                INTEGER DEFAULT 0,
    -- DNS 查询（上次计算时间）
    dns_queries_last_time               DATETIME,
    -- 已被过滤器拦截
    blocked_filtering                   INTEGER DEFAULT 0,
    -- 已被过滤器拦截（API返回值）
    blocked_filtering_api_value         INTEGER DEFAULT 0,
    -- 已被过滤器拦截（历史最大值）
    blocked_filtering_last_max          INTEGER DEFAULT 0,
    -- 已被过滤器拦截（上次计算时间）
    blocked_filtering_last_time         DATETIME,
    -- 被拦截的恶意/钓鱼网站
    replaced_safebrowsing               INTEGER DEFAULT 0,
    -- 被拦截的恶意/钓鱼网站（API返回值）
    replaced_safebrowsing_api_value     INTEGER DEFAULT 0,
    -- 被拦截的恶意/钓鱼网站（历史最大值）
    replaced_safebrowsing_last_max      INTEGER DEFAULT 0,
    -- 被拦截的恶意/钓鱼网站（上次计算时间）
    replaced_safebrowsing_last_time     DATETIME,
    -- 被拦截的成人网站
    replaced_parental                   INTEGER DEFAULT 0,
    -- 被拦截的成人网站（API返回值）
    replaced_parental_api_value         INTEGER DEFAULT 0,
    -- 被拦截的成人网站（历史最大值）
    replaced_parental_last_max          INTEGER DEFAULT 0,
    -- 被拦截的成人网站（上次计算时间）
    replaced_parental_last_time         DATETIME,
    -- 强制安全搜索
    replaced_safesearch                 INTEGER DEFAULT 0,
    -- 强制安全搜索（API返回值）
    replaced_safesearch_api_value       INTEGER DEFAULT 0,
    -- 强制安全搜索（历史最大值）
    replaced_safesearch_last_max        INTEGER DEFAULT 0,
    -- 强制安全搜索（上次计算时间）
    replaced_safesearch_last_time       DATETIME,
    -- 创建时间
    created_at                          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_adguardhome_stats_total_created_at  ON adguardhome_stats_total(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_adguardhome_stats_total_account_id  ON adguardhome_stats_total(account_id DESC);

-- 账号
CREATE TABLE IF NOT EXISTS ikuai_account (
    -- 序号
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 设备名称/备注，如：总部-电信, 分店-联通
    name       TEXT NOT NULL,
    -- 管理地址，如 http://192.168.1.1 或 https://ikuai.example.com
    base_url   TEXT NOT NULL,
    -- 登录用户名
    username   TEXT NOT NULL,
    -- 登录密码
    password   TEXT NOT NULL,
    -- 版本
    version    TEXT,
    -- 是否在线
    is_online  INTEGER DEFAULT 0,
    -- 备注
    remark     TEXT
);

-- 网络配置 DNS服务 每日请求次数
CREATE TABLE IF NOT EXISTS ikuai_dns_dns_cache (
    -- 序号
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id            INTEGER NOT NULL,
    -- 日期
    date                  date NOT NULL DEFAULT CURRENT_DATE,
    -- 命中缓存
    hit                   INTEGER DEFAULT 0,
    -- 命中缓存（日增长量；相比前一天的 hit 变化，可为负）
    hit_daily_delta       INTEGER DEFAULT 0,
    -- 未命中缓存
    miss                  INTEGER DEFAULT 0,
    -- 未命中缓存（日增长量；相比前一天的 miss 变化，可为负）
    miss_daily_delta      INTEGER DEFAULT 0,
    -- 请求次数
    request               INTEGER DEFAULT 0,
    -- 请求次数（日增长量；相比前一天的 request 变化，可为负）
    request_daily_delta   INTEGER DEFAULT 0,
    -- 创建时间
    created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_created_at  ON ikuai_dns_dns_cache(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_account_id  ON ikuai_dns_dns_cache(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_date        ON ikuai_dns_dns_cache(date DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_account_date ON ikuai_dns_dns_cache(account_id DESC, date DESC);

-- 网络配置 DNS服务 累计请求次数
CREATE TABLE IF NOT EXISTS ikuai_dns_dns_cache_total (
    -- 序号
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id            INTEGER NOT NULL,
    -- 命中缓存
    hit                   INTEGER DEFAULT 0,
    -- 命中缓存（API返回值）
    hit_api_value         INTEGER DEFAULT 0,
    -- 命中缓存（历史最大值）
    hit_last_max          INTEGER DEFAULT 0,
    -- 命中缓存（上次计算时间）
    hit_last_time         DATETIME,
    -- 未命中缓存
    miss                  INTEGER DEFAULT 0,
    -- 未命中缓存（API返回值）
    miss_api_value        INTEGER DEFAULT 0,
    -- 未命中缓存（历史最大值）
    miss_last_max         INTEGER DEFAULT 0,
    -- 未命中缓存（上次计算时间）
    miss_last_time        DATETIME,
    -- 请求次数
    request               INTEGER DEFAULT 0,
    -- 请求次数（API返回值）
    request_api_value     INTEGER DEFAULT 0,
    -- 请求次数（历史最大值）
    request_last_max      INTEGER DEFAULT 0,
    -- 请求次数（上次计算时间）
    request_last_time     DATETIME,
    -- 创建时间
    created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_total_created_at  ON ikuai_dns_dns_cache_total(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_dns_dns_cache_total_account_id  ON ikuai_dns_dns_cache_total(account_id DESC);

-- 系统概览 WAN信息
CREATE TABLE IF NOT EXISTS ikuai_homepage_wan_stat (
    -- 序号
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id          INTEGER NOT NULL,
    -- 接口名称
    interface           TEXT NOT NULL,
    -- 父接口
    parent_interface    TEXT,
    -- IP 地址
    ip_addr             TEXT,
    -- 网关
    gateway             TEXT,
    -- 接入方式
    internet            TEXT,
    -- 自动切换
    auto_switch         TEXT,
    -- 检测结果
    result              TEXT,
    -- 错误信息
    errmsg              TEXT,
    -- 备注
    comment             TEXT,
    -- 运营商
    isp                 TEXT,
    -- 延迟 (ms)
    rtt                 REAL DEFAULT 0,
    -- 累计总流量
    total               INTEGER DEFAULT 0,
    -- 累计总流量（API返回值）
    total_api_value     INTEGER DEFAULT 0,
    -- 累计总流量（历史最大值）
    total_last_max      INTEGER DEFAULT 0,
    -- 累计总流量（上次计算时间）
    total_last_time     DATETIME,
    -- 创建时间
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_homepage_wan_stat_created_at  ON ikuai_homepage_wan_stat(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_homepage_wan_stat_account_id  ON ikuai_homepage_wan_stat(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_homepage_wan_stat_interface   ON ikuai_homepage_wan_stat(interface DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_homepage_wan_stat_account_intf ON ikuai_homepage_wan_stat(account_id DESC, interface DESC);

-- 监控中心 线路监控 IPv6线路详情
CREATE TABLE IF NOT EXISTS ikuai_ipv6_stream (
    -- 序号
    id                          INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                  INTEGER NOT NULL,
    -- 线路
    interface                   TEXT NOT NULL,
    -- 累计上行
    total_upload                INTEGER DEFAULT 0,
    -- 累计上行（API返回值）
    total_upload_api_value      INTEGER DEFAULT 0,
    -- 累计上行（历史最大值）
    total_upload_last_max       INTEGER DEFAULT 0,
    -- 累计上行（上次计算时间）
    total_upload_last_time      DATETIME,
    -- 累计下行
    total_download              INTEGER DEFAULT 0,
    -- 累计下行（API返回值）
    total_download_api_value    INTEGER DEFAULT 0,
    -- 累计下行（历史最大值）
    total_download_last_max     INTEGER DEFAULT 0,
    -- 累计下行（上次计算时间）
    total_download_last_time    DATETIME,
    -- 创建时间
    created_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_ipv6_stream_created_at  ON ikuai_ipv6_stream(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_ipv6_stream_account_id  ON ikuai_ipv6_stream(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_ipv6_stream_interface   ON ikuai_ipv6_stream(interface DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_ipv6_stream_account_intf ON ikuai_ipv6_stream(account_id DESC, interface DESC);

-- 监控中心 行为洞察 协议列表
CREATE TABLE IF NOT EXISTS ikuai_monitor_app_flow_proto3_list (
    -- 序号
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id              INTEGER NOT NULL,
    -- 应用ID
    appid                   INTEGER NOT NULL,
    -- 应用名称
    appname                 TEXT,
    -- 协议1ID
    proto1_id               TEXT NOT NULL,
    -- 协议1名称
    proto1_name             TEXT,
    -- 协议2ID
    proto2_id               TEXT NOT NULL,
    -- 协议2名称
    proto2_name             TEXT,
    -- 累计上行
    total_up                INTEGER DEFAULT 0,
    -- 累计上行（API返回值）
    total_up_api_value      INTEGER DEFAULT 0,
    -- 累计上行（历史最大值）
    total_up_last_max       INTEGER DEFAULT 0,
    -- 累计上行（上次计算时间）
    total_up_last_time      DATETIME,
    -- 累计下行
    total_down              INTEGER DEFAULT 0,
    -- 累计下行（API返回值）
    total_down_api_value    INTEGER DEFAULT 0,
    -- 累计下行（历史最大值）
    total_down_last_max     INTEGER DEFAULT 0,
    -- 累计下行（上次计算时间）
    total_down_last_time    DATETIME,
    -- 累计
    total                   INTEGER DEFAULT 0,
    -- 累计（API返回值）
    total_api_value         INTEGER DEFAULT 0,
    -- 累计（历史最大值）
    total_last_max          INTEGER DEFAULT 0,
    -- 累计（上次计算时间）
    total_last_time         DATETIME,
    -- 创建时间
    created_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_app_flow_proto3_list_created_at ON ikuai_monitor_app_flow_proto3_list(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_app_flow_proto3_list_account_id ON ikuai_monitor_app_flow_proto3_list(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_app_flow_proto3_list_app_proto   ON ikuai_monitor_app_flow_proto3_list(appid DESC, proto1_id DESC, proto2_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_app_flow_proto3_list_acct_app    ON ikuai_monitor_app_flow_proto3_list(account_id DESC, appid DESC, proto1_id DESC, proto2_id DESC);

-- 监控中心 线路监控 线路监控
CREATE TABLE IF NOT EXISTS ikuai_monitor_iface_iface_stream (
    -- 序号
    id                          INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                  INTEGER NOT NULL,
    -- 线路
    interface                   TEXT NOT NULL,
    -- IP地址
    ip_addr                     TEXT,
    -- 累计上行
    total_up                    INTEGER DEFAULT 0,
    -- 累计上行（API返回值）
    total_up_api_value          INTEGER DEFAULT 0,
    -- 累计上行（历史最大值）
    total_up_last_max           INTEGER DEFAULT 0,
    -- 累计上行（上次计算时间）
    total_up_last_time          DATETIME,
    -- 累计下行
    total_down                  INTEGER DEFAULT 0,
    -- 累计下行（API返回值）
    total_down_api_value        INTEGER DEFAULT 0,
    -- 累计下行（历史最大值）
    total_down_last_max         INTEGER DEFAULT 0,
    -- 累计下行（上次计算时间）
    total_down_last_time        DATETIME,
    -- 创建时间
    created_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_iface_iface_stream_created_at  ON ikuai_monitor_iface_iface_stream(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_iface_iface_stream_account_id  ON ikuai_monitor_iface_iface_stream(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_iface_iface_stream_interface   ON ikuai_monitor_iface_iface_stream(interface DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_iface_iface_stream_account_intf ON ikuai_monitor_iface_iface_stream(account_id DESC, interface DESC);

-- 监控中心 终端监控
CREATE TABLE IF NOT EXISTS ikuai_monitor_lanip (
    -- 序号
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id              INTEGER NOT NULL,
    -- 名称
    termname                TEXT,
    -- IP
    ip_addr                 TEXT,
    -- 连接地址
    link_addr               TEXT,
    -- IP版本
    ip_version              TEXT NOT NULL DEFAULT '4',
    -- MAC
    mac                     TEXT NOT NULL,
    -- 连接方式
    interface               TEXT,
    -- 累计上行
    total_up                INTEGER DEFAULT 0,
    -- 累计上行（API返回值）
    total_up_api_value      INTEGER DEFAULT 0,
    -- 累计上行（历史最大值）
    total_up_last_max       INTEGER DEFAULT 0,
    -- 累计上行（上次计算时间）
    total_up_last_time      DATETIME,
    -- 累计下行
    total_down              INTEGER DEFAULT 0,
    -- 累计下行（API返回值）
    total_down_api_value    INTEGER DEFAULT 0,
    -- 累计下行（历史最大值）
    total_down_last_max     INTEGER DEFAULT 0,
    -- 累计下行（上次计算时间）
    total_down_last_time    DATETIME,
    -- 今日累计
    today_total             INTEGER DEFAULT 0,
    -- 今日累计（API返回值）
    today_total_api_value   INTEGER DEFAULT 0,
    -- 今日累计（历史最大值）
    today_total_last_max    INTEGER DEFAULT 0,
    -- 今日累计（上次计算时间）
    today_total_last_time   DATETIME,
    -- 连接时间
    uptime                  DATETIME,
    -- 退出时间
    logout_time             DATETIME,
    -- 客户端类型
    client_type             TEXT,
    -- 客户端类型id
    client_typeid           INTEGER,
    -- 客户端厂商
    client_vendor           TEXT,
    -- 客户端型号
    client_model            TEXT,
    -- 创建时间
    created_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_lanip_created_at  ON ikuai_monitor_lanip(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_lanip_account_id  ON ikuai_monitor_lanip(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_lanip_mac_version ON ikuai_monitor_lanip(mac DESC, ip_version DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_lanip_acct_mac_ver ON ikuai_monitor_lanip(account_id DESC, mac DESC, ip_version DESC);

-- 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端
CREATE TABLE IF NOT EXISTS ikuai_monitor_system_load (
    -- 序号
    id                              INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                      INTEGER NOT NULL,
    -- 日期
    date                            date NOT NULL DEFAULT CURRENT_DATE,
    -- 接收包数
    rx_packages                     INTEGER DEFAULT 0,
    -- 发送包数
    tx_packages                     INTEGER DEFAULT 0,
    -- 总转发包数
    total_packages                  INTEGER DEFAULT 0,
    -- 总转发包数（日增长量；相比前一天的 total_packages 变化，可为负）
    total_packages_daily_delta      INTEGER DEFAULT 0,
    -- 最大上传速度（字节/秒）
    max_upload                      INTEGER DEFAULT 0,
    -- 最大下载速度（字节/秒）
    max_download                    INTEGER DEFAULT 0,
    -- 连接数
    conn_num                        INTEGER DEFAULT 0,
    -- 连接数（日增长量；相比前一天的 conn_num 变化，可为负）
    conn_num_daily_delta            INTEGER DEFAULT 0,
    -- 在线终端数
    on_terminal                     INTEGER DEFAULT 0,
    -- 在线终端数（日增长量；相比前一天的 on_terminal 变化，可为负）
    on_terminal_daily_delta         INTEGER DEFAULT 0,
    -- 创建时间
    created_at                      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_system_load_created_at  ON ikuai_monitor_system_load(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_system_load_account_id  ON ikuai_monitor_system_load(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_system_load_date        ON ikuai_monitor_system_load(date DESC);
CREATE INDEX IF NOT EXISTS idx_ikuai_monitor_system_load_account_date ON ikuai_monitor_system_load(account_id DESC, date DESC);

-- 指标原始采集数据（小时/分钟级）
CREATE TABLE IF NOT EXISTS monitor_metric_raw (
    -- 序号
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id    INTEGER NOT NULL,
    -- 采集时间
    time          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 业务逻辑表名
    metric_type   TEXT NOT NULL,
    -- 具体的列名
    sub_type      TEXT NOT NULL,
    -- 唯一标识
    identifier    TEXT NOT NULL,
    -- 接口原始值 current
    value         REAL DEFAULT 0,
    -- 创建时间
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_monitor_metric_raw_account_identifier ON monitor_metric_raw(account_id DESC, identifier DESC, metric_type DESC, sub_type DESC, time DESC);

-- SmartDNS账号
CREATE TABLE IF NOT EXISTS smart_dns_account (
    -- 序号
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 设备名称/备注，如：总部-电信, 分店-联通
    name       TEXT NOT NULL,
    -- 管理地址，如 http://192.168.1.1:6080 或 https://smartdns.example.com
    base_url   TEXT NOT NULL,
    -- 登录用户名
    username   TEXT NOT NULL,
    -- 登录密码
    password   TEXT NOT NULL,
    -- 版本
    version    TEXT,
    -- 是否在线
    is_online  INTEGER DEFAULT 0,
    -- 备注
    remark     TEXT
);

-- SmartDNS 客户端Top
CREATE TABLE IF NOT EXISTS smart_dns_client_top (
    -- 序号
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id        INTEGER NOT NULL,
    -- 客户端IP
    client_ip         TEXT NOT NULL,
    -- 次数
    count             INTEGER DEFAULT 0,
    -- 次数（API返回值）
    count_api_value   INTEGER DEFAULT 0,
    -- 次数（历史最大值）
    count_last_max    INTEGER DEFAULT 0,
    -- 次数（上次计算时间）
    count_last_time   DATETIME,
    -- 创建时间
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_smart_dns_client_top_created_at  ON smart_dns_client_top(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_client_top_account_id  ON smart_dns_client_top(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_client_top_client_ip   ON smart_dns_client_top(client_ip DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_client_top_account_ip  ON smart_dns_client_top(account_id DESC, client_ip DESC);

-- SmartDNS 域名Top
CREATE TABLE IF NOT EXISTS smart_dns_domain_top (
    -- 序号
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id        INTEGER NOT NULL,
    -- 域名
    domain            TEXT NOT NULL,
    -- 次数
    count             INTEGER DEFAULT 0,
    -- 次数（API返回值）
    count_api_value   INTEGER DEFAULT 0,
    -- 次数（历史最大值）
    count_last_max    INTEGER DEFAULT 0,
    -- 次数（上次计算时间）
    count_last_time   DATETIME,
    -- 创建时间
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_smart_dns_domain_top_created_at    ON smart_dns_domain_top(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_domain_top_account_id    ON smart_dns_domain_top(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_domain_top_domain        ON smart_dns_domain_top(domain DESC);
CREATE INDEX IF NOT EXISTS idx_smart_dns_domain_top_account_domain ON smart_dns_domain_top(account_id DESC, domain DESC);

-- SmartDNS 日统计次数
CREATE TABLE IF NOT EXISTS smartdns_daily_stats (
    -- 序号
    id                          INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                  INTEGER NOT NULL,
    -- 日期
    date                        date NOT NULL DEFAULT CURRENT_DATE,
    -- 查询次数
    query_count                 INTEGER DEFAULT 0,
    -- 查询次数（日增长量；相比前一天的 query_count 变化，可为负）
    query_count_daily_delta     INTEGER DEFAULT 0,
    -- 创建时间
    created_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_smartdns_daily_stats_created_at  ON smartdns_daily_stats(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_smartdns_daily_stats_account_id  ON smartdns_daily_stats(account_id DESC);
CREATE INDEX IF NOT EXISTS idx_smartdns_daily_stats_date        ON smartdns_daily_stats(date DESC);
CREATE INDEX IF NOT EXISTS idx_smartdns_daily_stats_account_date ON smartdns_daily_stats(account_id DESC, date DESC);

-- SmartDNS 统计总次数
CREATE TABLE IF NOT EXISTS smartdns_stats_total (
    -- 序号
    id                              INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 账号序号
    account_id                      INTEGER NOT NULL,
    -- 总查询次数
    total_query_count               INTEGER DEFAULT 0,
    -- 总查询次数（API返回值）
    total_query_count_api_value     INTEGER DEFAULT 0,
    -- 总查询次数（历史最大值）
    total_query_count_last_max      INTEGER DEFAULT 0,
    -- 总查询次数（上次计算时间）
    total_query_count_last_time     DATETIME,
    -- 被阻止的查询次数
    block_query_count               INTEGER DEFAULT 0,
    -- 被阻止的查询次数（API返回值）
    block_query_count_api_value     INTEGER DEFAULT 0,
    -- 被阻止的查询次数（历史最大值）
    block_query_count_last_max      INTEGER DEFAULT 0,
    -- 被阻止的查询次数（上次计算时间）
    block_query_count_last_time     DATETIME,
    -- 缓存命中率
    cache_hit_rate                  REAL DEFAULT 0,
    -- 缓存命中率（API返回值）
    cache_hit_rate_api_value        REAL DEFAULT 0,
    -- 缓存命中率（历史最大值）
    cache_hit_rate_last_max         REAL DEFAULT 0,
    -- 缓存命中率（上次计算时间）
    cache_hit_rate_last_time        DATETIME,
    -- 缓存数量
    cache_number                    INTEGER DEFAULT 0,
    -- 缓存数量（API返回值）
    cache_number_api_value          INTEGER DEFAULT 0,
    -- 缓存数量（历史最大值）
    cache_number_last_max           INTEGER DEFAULT 0,
    -- 缓存数量（上次计算时间）
    cache_number_last_time          DATETIME,
    -- 缓存内存大小
    cache_memory_size               INTEGER DEFAULT 0,
    -- 缓存内存大小（API返回值）
    cache_memory_size_api_value     INTEGER DEFAULT 0,
    -- 缓存内存大小（历史最大值）
    cache_memory_size_last_max      INTEGER DEFAULT 0,
    -- 缓存内存大小（上次计算时间）
    cache_memory_size_last_time     DATETIME,
    -- 平均查询时间
    avg_query_time                  REAL DEFAULT 0,
    -- 平均查询时间（API返回值）
    avg_query_time_api_value        REAL DEFAULT 0,
    -- 平均查询时间（历史最大值）
    avg_query_time_last_max         REAL DEFAULT 0,
    -- 平均查询时间（上次计算时间）
    avg_query_time_last_time        DATETIME,
    -- 创建时间
    created_at                      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间
    updated_at                      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_smartdns_stats_total_created_at  ON smartdns_stats_total(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_smartdns_stats_total_account_id  ON smartdns_stats_total(account_id DESC);
