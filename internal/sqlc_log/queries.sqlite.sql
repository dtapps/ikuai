-- name: CreateHttpLog :one
-- CreateHttpLog creates a new http log record
INSERT INTO http_log (
    hostname, method, url, request_headers, request_body,
    status_code, response_headers, response_body, elapse_time,
    is_error, created_at, go_version, plugin_version
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version;

-- name: DeleteHttpLogsBeforeTime :exec
-- DeleteHttpLogsBeforeTime deletes http logs before a time
DELETE FROM http_log WHERE created_at < ?;
