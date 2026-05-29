-- HttpLog table schema for PostgreSQL

CREATE TABLE IF NOT EXISTS http_log (
    id               BIGSERIAL PRIMARY KEY,
    hostname         VARCHAR(255),
    method           VARCHAR(10),
    url              TEXT,
    request_headers  JSONB,
    request_body     JSONB,
    status_code      INTEGER,
    response_headers JSONB,
    response_body    JSONB,
    elapse_time      BIGINT,
    is_error         BOOLEAN DEFAULT FALSE,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    go_version       VARCHAR(50),
    plugin_version   VARCHAR(50)
);

COMMENT ON TABLE http_log IS 'HTTP request logs';
COMMENT ON COLUMN http_log.id IS 'Request log ID';
COMMENT ON COLUMN http_log.hostname IS 'Hostname';
COMMENT ON COLUMN http_log.method IS 'HTTP method';
COMMENT ON COLUMN http_log.url IS 'Request URL';
COMMENT ON COLUMN http_log.request_headers IS 'Request headers';
COMMENT ON COLUMN http_log.request_body IS 'Request body';
COMMENT ON COLUMN http_log.status_code IS 'HTTP status code';
COMMENT ON COLUMN http_log.response_headers IS 'Response headers';
COMMENT ON COLUMN http_log.response_body IS 'Response body';
COMMENT ON COLUMN http_log.elapse_time IS 'Elapsed time in milliseconds';
COMMENT ON COLUMN http_log.is_error IS 'Is error (5xx, 4xx)';
COMMENT ON COLUMN http_log.created_at IS 'Request time';
COMMENT ON COLUMN http_log.go_version IS 'Go version';
COMMENT ON COLUMN http_log.plugin_version IS 'Plugin version';

CREATE INDEX IF NOT EXISTS idx_httplog_hostname ON http_log(hostname);
CREATE INDEX IF NOT EXISTS idx_httplog_method ON http_log(method);
CREATE INDEX IF NOT EXISTS idx_httplog_url ON http_log(url);
CREATE INDEX IF NOT EXISTS idx_httplog_status_code ON http_log(status_code);
CREATE INDEX IF NOT EXISTS idx_httplog_created_at ON http_log(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_httplog_is_error ON http_log(is_error);
