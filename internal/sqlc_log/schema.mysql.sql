-- HttpLog table schema for MySQL

CREATE TABLE IF NOT EXISTS http_log (
    id               BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT 'Request log ID',
    hostname         VARCHAR(255) COMMENT 'Hostname',
    method           VARCHAR(10) COMMENT 'HTTP method',
    url              TEXT COMMENT 'Request URL',
    request_headers  JSON COMMENT 'Request headers',
    request_body     JSON COMMENT 'Request body',
    status_code      INT COMMENT 'HTTP status code',
    response_headers JSON COMMENT 'Response headers',
    response_body    JSON COMMENT 'Response body',
    elapse_time      BIGINT COMMENT 'Elapsed time in milliseconds',
    is_error         TINYINT(1) DEFAULT 0 COMMENT 'Is error (5xx, 4xx)',
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT 'Request time',
    go_version       VARCHAR(50) COMMENT 'Go version',
    plugin_version   VARCHAR(50) COMMENT 'Plugin version',
    INDEX idx_hostname (hostname),
    INDEX idx_method (method),
    INDEX idx_url (url(255)),
    INDEX idx_status_code (status_code),
    INDEX idx_created_at (created_at DESC),
    INDEX idx_is_error (is_error)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='HTTP request logs';
