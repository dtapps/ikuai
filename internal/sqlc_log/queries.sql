-- name: CreateHttpLog :one
-- CreateHttpLog creates a new http log record
INSERT INTO http_log (
    hostname, method, url, request_headers, request_body,
    status_code, response_headers, response_body, elapse_time,
    is_error, created_at, go_version, plugin_version
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version;

-- name: GetHttpLogByID :one
-- GetHttpLogByID gets a http log by ID
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE id = ? LIMIT 1;

-- name: ListHttpLogs :many
-- ListHttpLogs lists http logs with pagination
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListHttpLogsByHostname :many
-- ListHttpLogsByHostname lists http logs by hostname
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE hostname = ? ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListHttpLogsByMethod :many
-- ListHttpLogsByMethod lists http logs by method
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE method = ? ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListHttpLogsByStatusCode :many
-- ListHttpLogsByStatusCode lists http logs by status code
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE status_code = ? ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListHttpLogsByTimeRange :many
-- ListHttpLogsByTimeRange lists http logs by time range
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE created_at BETWEEN ? AND ? ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: ListHttpLogsByError :many
-- ListHttpLogsByError lists error http logs
SELECT id, hostname, method, url, request_headers, request_body, status_code, response_headers, response_body, elapse_time, is_error, created_at, go_version, plugin_version
FROM http_log WHERE is_error = 1 ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: DeleteHttpLog :exec
-- DeleteHttpLog deletes a http log by ID
DELETE FROM http_log WHERE id = ?;

-- name: DeleteHttpLogsBeforeTime :exec
-- DeleteHttpLogsBeforeTime deletes http logs before a time
DELETE FROM http_log WHERE created_at < ?;

-- name: CountHttpLogs :one
-- CountHttpLogs counts all http logs
SELECT COUNT(*) FROM http_log;

-- name: CountHttpLogsByError :one
-- CountHttpLogsByError counts error http logs
SELECT COUNT(*) FROM http_log WHERE is_error = 1;

-- name: CountHttpLogsByTimeRange :one
-- CountHttpLogsByTimeRange counts http logs in time range
SELECT COUNT(*) FROM http_log WHERE created_at BETWEEN ? AND ?;

-- name: GetHttpLogStatsByHour :many
-- GetHttpLogStatsByHour gets hourly stats
SELECT
    strftime('%Y-%m-%d %H:00:00', created_at) as hour,
    COUNT(*) as total_count,
    SUM(CASE WHEN is_error THEN 1 ELSE 0 END) as error_count,
    AVG(elapse_time) as avg_elapse_time,
    MAX(elapse_time) as max_elapse_time
FROM http_log
WHERE created_at BETWEEN ? AND ?
GROUP BY strftime('%Y-%m-%d %H:00:00', created_at)
ORDER BY hour DESC;

-- name: GetHttpLogTopUrls :many
-- GetHttpLogTopUrls gets top URLs by request count
SELECT
    url,
    COUNT(*) as request_count,
    AVG(elapse_time) as avg_elapse_time
FROM http_log
WHERE created_at BETWEEN ? AND ?
GROUP BY url
ORDER BY request_count DESC
LIMIT ?;
