-- name: CreateHttpLog :one
-- CreateHttpLog creates a new http log record
INSERT INTO http_log (
    hostname, method, url, request_headers, request_body,
    status_code, response_headers, response_body, elapse_time,
    is_error, created_at, go_version, plugin_version
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: GetHttpLogByID :one
-- GetHttpLogByID gets a http log by ID
SELECT * FROM http_log WHERE id = $1 LIMIT 1;

-- name: ListHttpLogs :many
-- ListHttpLogs lists http logs with pagination
SELECT * FROM http_log ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: ListHttpLogsByHostname :many
-- ListHttpLogsByHostname lists http logs by hostname
SELECT * FROM http_log WHERE hostname = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListHttpLogsByMethod :many
-- ListHttpLogsByMethod lists http logs by method
SELECT * FROM http_log WHERE method = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListHttpLogsByStatusCode :many
-- ListHttpLogsByStatusCode lists http logs by status code
SELECT * FROM http_log WHERE status_code = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListHttpLogsByTimeRange :many
-- ListHttpLogsByTimeRange lists http logs by time range
SELECT * FROM http_log WHERE created_at BETWEEN $1 AND $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4;

-- name: ListHttpLogsByError :many
-- ListHttpLogsByError lists error http logs
SELECT * FROM http_log WHERE is_error = TRUE ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: DeleteHttpLog :exec
-- DeleteHttpLog deletes a http log by ID
DELETE FROM http_log WHERE id = $1;

-- name: DeleteHttpLogsBeforeTime :exec
-- DeleteHttpLogsBeforeTime deletes http logs before a time
DELETE FROM http_log WHERE created_at < $1;

-- name: CountHttpLogs :one
-- CountHttpLogs counts all http logs
SELECT COUNT(*) FROM http_log;

-- name: CountHttpLogsByError :one
-- CountHttpLogsByError counts error http logs
SELECT COUNT(*) FROM http_log WHERE is_error = TRUE;

-- name: CountHttpLogsByTimeRange :one
-- CountHttpLogsByTimeRange counts http logs in time range
SELECT COUNT(*) FROM http_log WHERE created_at BETWEEN $1 AND $2;

-- name: GetHttpLogStatsByHour :many
-- GetHttpLogStatsByHour gets hourly stats
SELECT
    TO_CHAR(created_at, 'YYYY-MM-DD HH24:00:00') as hour,
    COUNT(*) as total_count,
    SUM(CASE WHEN is_error THEN 1 ELSE 0 END) as error_count,
    AVG(elapse_time) as avg_elapse_time,
    MAX(elapse_time) as max_elapse_time
FROM http_log
WHERE created_at BETWEEN $1 AND $2
GROUP BY TO_CHAR(created_at, 'YYYY-MM-DD HH24:00:00')
ORDER BY hour DESC;

-- name: GetHttpLogTopUrls :many
-- GetHttpLogTopUrls gets top URLs by request count
SELECT
    url,
    COUNT(*) as request_count,
    AVG(elapse_time) as avg_elapse_time
FROM http_log
WHERE created_at BETWEEN $1 AND $2
GROUP BY url
ORDER BY request_count DESC
LIMIT $3;
