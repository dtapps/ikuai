
-- name: SelectHttpLog :one
-- Select one HttpLog using id
SELECT
    id
 ,  hostname
 ,  method
 ,  url
 ,  request_headers
 ,  request_body
 ,  status_code
 ,  response_headers
 ,  response_body
 ,  elapse_time
 ,  is_error
 ,  created_at
 ,  go_version
 ,  plugin_version
FROM http_log
WHERE id = @id ;

-- name: DeleteHttpLog :exec
-- Delete one HttpLog using id
DELETE FROM http_log
WHERE id = @id ;

-- name: UpdateHttpLog :one
-- Update one row of HttpLog using id
UPDATE http_log
SET 
    hostname = @hostname
 ,  method = @method
 ,  url = @url
 ,  request_headers = @request_headers
 ,  request_body = @request_body
 ,  status_code = @status_code
 ,  response_headers = @response_headers
 ,  response_body = @response_body
 ,  elapse_time = @elapse_time
 ,  is_error = @is_error
 ,  created_at = @created_at
 ,  go_version = @go_version
 ,  plugin_version = @plugin_version
WHERE id = @id
RETURNING * ;

-- name: InsertHttpLog :one
-- Insert one row of HttpLog
INSERT INTO http_log
( 
    hostname
 ,  method
 ,  url
 ,  request_headers
 ,  request_body
 ,  status_code
 ,  response_headers
 ,  response_body
 ,  elapse_time
 ,  is_error
 ,  created_at
 ,  go_version
 ,  plugin_version
) VALUES (
    @hostname
 ,  @method
 ,  @url
 ,  @request_headers
 ,  @request_body
 ,  @status_code
 ,  @response_headers
 ,  @response_body
 ,  @elapse_time
 ,  @is_error
 ,  @created_at
 ,  @go_version
 ,  @plugin_version
)
RETURNING * ;

-- name: ListHttpLog :many
-- Lists 1000 HttpLog having id > @id
SELECT * FROM http_log
WHERE id > @id
ORDER BY id
LIMIT 1000 ;

-- name: CountHttpLog :one
-- Count # of HttpLog
SELECT count(*) as httplog_count from http_log ;

