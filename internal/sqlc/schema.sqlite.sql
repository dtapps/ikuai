-- ==========================================
-- 1. AdGuardHome账号 表
-- ==========================================
-- AdGuardHome账号
CREATE TABLE adguardhome_account (
    id          INTEGER PRIMARY KEY AUTOINCREMENT, -- 序号
    name        TEXT NOT NULL,                     -- 设备名称/备注
    base_url    TEXT NOT NULL,                     -- 管理地址
    username    TEXT NOT NULL,                     -- 登录用户名
    password    TEXT NOT NULL,                     -- 登录密码
    version     TEXT,                              -- 版本
    is_online   INTEGER NOT NULL DEFAULT 0,        -- 是否在线
    remark      TEXT                               -- 备注
);

-- ==========================================
-- 2. AdGuardHome 客户端Top 表
-- ==========================================
-- AdGuardHome 客户端Top
CREATE TABLE adguardhome_client_top (
    id               INTEGER PRIMARY KEY AUTOINCREMENT, -- 序号
    account_id       INTEGER NOT NULL,                  -- 账号序号
    client_ip        TEXT NOT NULL,                     -- 客户端IP
    count            INTEGER NOT NULL DEFAULT 0,        -- 次数
    count_api_value  INTEGER NOT NULL DEFAULT 0,        -- 次数（API返回值）
    count_last_max   INTEGER NOT NULL DEFAULT 0,        -- 次数（历史最大值）
    count_last_time  DATETIME,                          -- 次数（上次计算时间）
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 创建时间
    updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 更新时间
    CONSTRAINT fk_adguardhome_client_top_account 
        FOREIGN KEY (account_id) 
        REFERENCES adguardhome_account(id) 
        ON DELETE CASCADE
);

CREATE INDEX idx_adguardhome_client_top_created_at ON adguardhome_client_top (created_at DESC);
CREATE INDEX idx_adguardhome_client_top_account_id ON adguardhome_client_top (account_id DESC);
CREATE INDEX idx_adguardhome_client_top_client_ip ON adguardhome_client_top (client_ip DESC);
CREATE INDEX idx_adguardhome_client_top_account_client_ip ON adguardhome_client_top (account_id DESC, client_ip DESC);


-- ==========================================
-- 3. AdGuardHome 日统计次数 表
-- ==========================================
-- AdGuardHome 日统计次数
CREATE TABLE adguardhome_daily_stats (
    id                               INTEGER PRIMARY KEY AUTOINCREMENT, -- 序号
    account_id                       INTEGER NOT NULL,                  -- 账号序号
    date                             TEXT NOT NULL DEFAULT CURRENT_DATE, -- 日期
    dns_queries                      INTEGER NOT NULL DEFAULT 0,        -- DNS 查询
    dns_queries_daily_delta          INTEGER NOT NULL DEFAULT 0,        -- DNS 查询（日增长量）
    blocked_filtering                INTEGER NOT NULL DEFAULT 0,        -- 已被过滤器拦截
    blocked_filtering_daily_delta    INTEGER NOT NULL DEFAULT 0,        -- 已被过滤器拦截（日增长量）
    replaced_safebrowsing            INTEGER NOT NULL DEFAULT 0,        -- 被拦截的恶意/钓鱼网站
    replaced_safebrowsing_daily_delta INTEGER NOT NULL DEFAULT 0,       -- 被拦截的恶意/钓鱼网站（日增长量）
    replaced_parental                INTEGER NOT NULL DEFAULT 0,        -- 被拦截的成人网站
    replaced_parental_daily_delta    INTEGER NOT NULL DEFAULT 0,        -- 被拦截的成人网站（日增长量）
    created_at                       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 创建时间
    updated_at                       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 更新时间
    CONSTRAINT fk_adguardhome_daily_stats_account 
        FOREIGN KEY (account_id) 
        REFERENCES adguardhome_account(id) 
        ON DELETE CASCADE,
    CONSTRAINT unique_account_date UNIQUE (account_id, date)
);

CREATE INDEX idx_adguardhome_daily_stats_created_at ON adguardhome_daily_stats (created_at DESC);
CREATE INDEX idx_adguardhome_daily_stats_account_id ON adguardhome_daily_stats (account_id DESC);
CREATE INDEX idx_adguardhome_daily_stats_date ON adguardhome_daily_stats (date DESC);
CREATE INDEX idx_adguardhome_daily_stats_account_date ON adguardhome_daily_stats (account_id DESC, date DESC);


-- ==========================================
-- 4. AdGuardHome 域名Top 表
-- ==========================================
-- AdGuardHome 域名Top
CREATE TABLE adguardhome_domain_top (
    id               INTEGER PRIMARY KEY AUTOINCREMENT, -- 序号
    account_id       INTEGER NOT NULL,                  -- 账号序号
    domain           TEXT NOT NULL,                     -- 域名
    count            INTEGER NOT NULL DEFAULT 0,        -- 次数
    count_api_value  INTEGER NOT NULL DEFAULT 0,        -- 次数（API返回值）
    count_last_max   INTEGER NOT NULL DEFAULT 0,        -- 次数（历史最大值）
    count_last_time  DATETIME,                          -- 次数（上次计算时间）
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 创建时间
    updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 更新时间
    CONSTRAINT fk_adguardhome_domain_top_account 
        FOREIGN KEY (account_id) 
        REFERENCES adguardhome_account(id) 
        ON DELETE CASCADE
);

CREATE INDEX idx_adguardhome_domain_top_created_at ON adguardhome_domain_top (created_at DESC);
CREATE INDEX idx_adguardhome_domain_top_account_id ON adguardhome_domain_top (account_id DESC);
CREATE INDEX idx_adguardhome_domain_top_domain ON adguardhome_domain_top (domain DESC);
CREATE INDEX idx_adguardhome_domain_top_account_domain ON adguardhome_domain_top (account_id DESC, domain DESC);


-- ==========================================
-- 5. AdGuardHome 统计总次数 表
-- ==========================================
-- AdGuardHome 统计总次数
CREATE TABLE adguardhome_stats_total (
    id                                  INTEGER PRIMARY KEY AUTOINCREMENT, -- 序号
    account_id                          INTEGER NOT NULL,                  -- 账号序号
    dns_queries                         INTEGER NOT NULL DEFAULT 0,        -- DNS 查询
    dns_queries_api_value               INTEGER NOT NULL DEFAULT 0,        -- DNS 查询（API返回值）
    dns_queries_last_max                INTEGER NOT NULL DEFAULT 0,        -- DNS 查询（历史最大值）
    dns_queries_last_time               DATETIME,                          -- DNS 查询（上次计算时间）
    blocked_filtering                   INTEGER NOT NULL DEFAULT 0,        -- 已被过滤器拦截
    blocked_filtering_api_value         INTEGER NOT NULL DEFAULT 0,        -- 已被过滤器拦截（API返回值）
    blocked_filtering_last_max          INTEGER NOT NULL DEFAULT 0,        -- 已被过滤器拦截（历史最大值）
    blocked_filtering_last_time         DATETIME,                          -- 已被过滤器拦截（上次计算时间）
    replaced_safebrowsing               INTEGER NOT NULL DEFAULT 0,        -- 被拦截的恶意/钓鱼网站
    replaced_safebrowsing_api_value     INTEGER NOT NULL DEFAULT 0,        -- 被拦截的恶意/钓鱼网站（API返回值）
    replaced_safebrowsing_last_max      INTEGER NOT NULL DEFAULT 0,        -- 被拦截的恶意/钓鱼网站（历史最大值）
    replaced_safebrowsing_last_time     DATETIME,                          -- 被拦截的恶意/钓鱼网站（上次计算时间）
    replaced_parental                   INTEGER NOT NULL DEFAULT 0,        -- 被拦截的成人网站
    replaced_parental_api_value         INTEGER NOT NULL DEFAULT 0,        -- 被拦截的成人网站（API返回值）
    replaced_parental_last_max          INTEGER NOT NULL DEFAULT 0,        -- 被拦截的成人网站（历史最大值）
    replaced_parental_last_time         DATETIME,                          -- 被拦截的成人网站（上次计算时间）
    replaced_safesearch                 INTEGER NOT NULL DEFAULT 0,        -- 强制安全搜索
    replaced_safesearch_api_value       INTEGER NOT NULL DEFAULT 0,        -- 强制安全搜索（API返回值）
    replaced_safesearch_last_max        INTEGER NOT NULL DEFAULT 0,        -- 强制安全搜索（历史最大值）
    replaced_safesearch_last_time       DATETIME,                          -- 强制安全搜索（上次计算时间）
    created_at                          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 创建时间
    updated_at                          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 更新时间
    CONSTRAINT fk_adguardhome_stats_total_account 
        FOREIGN KEY (account_id) 
        REFERENCES adguardhome_account(id) 
        ON DELETE CASCADE,
    CONSTRAINT unique_stats_total_account UNIQUE (account_id)
);

CREATE INDEX idx_adguardhome_stats_total_created_at ON adguardhome_stats_total (created_at DESC);
CREATE INDEX idx_adguardhome_stats_total_account_id ON adguardhome_stats_total (account_id DESC);