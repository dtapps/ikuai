-- HttpLog 表结构定义 (SQLite 语法)
-- http 请求日志

CREATE TABLE IF NOT EXISTS http_log (
    -- 请求日志序号
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    -- 主机名
    hostname         TEXT,
    -- 请求方法
    method           TEXT,
    -- 请求 URL
    url              TEXT,
    -- 请求头
    request_headers  JSON,
    -- 请求体
    request_body     JSON,
    -- 状态码
    status_code      INTEGER,
    -- 响应头
    response_headers JSON,
    -- 响应体
    response_body    JSON,
    -- 耗时, 单位:毫秒
    elapse_time      INTEGER,
    -- 是否出错（如 5xx、4xx）
    is_error         BOOLEAN DEFAULT 0,
    -- 请求时间
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Go 版本
    go_version       TEXT,
    -- 插件版本
    plugin_version   TEXT
);

-- 创建索引
-- 按请求主机名排序
CREATE INDEX IF NOT EXISTS idx_httplog_hostname ON http_log(hostname);
-- 按请求方式排序
CREATE INDEX IF NOT EXISTS idx_httplog_method ON http_log(method);
-- 按请求url排序
CREATE INDEX IF NOT EXISTS idx_httplog_url ON http_log(url);
-- 按响应状态码排序
CREATE INDEX IF NOT EXISTS idx_httplog_status_code ON http_log(status_code);
-- 按创建时间排序
CREATE INDEX IF NOT EXISTS idx_httplog_created_at ON http_log(created_at DESC);
-- 按是否出错排序
CREATE INDEX IF NOT EXISTS idx_httplog_is_error ON http_log(is_error);
