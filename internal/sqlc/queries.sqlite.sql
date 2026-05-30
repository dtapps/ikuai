-- name: CreateAccount :execresult
INSERT INTO adguardhome_account (
    name, base_url, username, password, version, is_online, remark
) VALUES (
    :name, :base_url, :username, :password, :version, :is_online, :remark
);

-- name: GetAccount :one
SELECT * FROM adguardhome_account WHERE id = :id LIMIT 1;

-- name: ListAccounts :many
SELECT * FROM adguardhome_account ORDER BY id DESC;

-- name: UpdateAccount :exec
UPDATE adguardhome_account
SET name = :name, base_url = :base_url, username = :username, password = :password, version = :version, is_online = :is_online, remark = :remark
WHERE id = :id;

-- name: UpdateAccountOnlineStatus :exec
UPDATE adguardhome_account SET is_online = :is_online WHERE id = :id;

-- name: DeleteAccount :exec
DELETE FROM adguardhome_account WHERE id = :id;


-- name: CreateClientTop :execresult
INSERT INTO adguardhome_client_top (
    account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
) VALUES (
    :account_id, :client_ip, :count, :count_api_value, :count_last_max, :count_last_time, COALESCE(:created_at, CURRENT_TIMESTAMP), COALESCE(:updated_at, CURRENT_TIMESTAMP)
);

-- name: GetClientTop :one
SELECT * FROM adguardhome_client_top WHERE id = :id LIMIT 1;

-- name: ListClientTopsByAccount :many
SELECT * FROM adguardhome_client_top WHERE account_id = :account_id ORDER BY client_ip DESC, created_at DESC;

-- name: GetClientTopByAccountAndIp :one
SELECT * FROM adguardhome_client_top WHERE account_id = :account_id AND client_ip = :client_ip LIMIT 1;

-- name: UpdateClientTopCounts :exec
UPDATE adguardhome_client_top
SET count = :count, count_api_value = :count_api_value, count_last_max = :count_last_max, count_last_time = :count_last_time, updated_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: IncrementClientTopCount :exec
UPDATE adguardhome_client_top
SET count = count + :amount, updated_at = CURRENT_TIMESTAMP
WHERE account_id = :account_id AND client_ip = :client_ip;

-- name: DeleteClientTop :exec
DELETE FROM adguardhome_client_top WHERE id = :id;


-- name: CreateDailyStats :execresult
INSERT INTO adguardhome_daily_stats (
    account_id, date, dns_queries, dns_queries_daily_delta, blocked_filtering, 
    blocked_filtering_daily_delta, replaced_safebrowsing, replaced_safebrowsing_daily_delta, 
    replaced_parental, replaced_parental_daily_delta, created_at, updated_at
) VALUES (
    :account_id, COALESCE(:date, CURRENT_DATE), :dns_queries, :dns_queries_daily_delta, :blocked_filtering, :blocked_filtering_daily_delta, :replaced_safebrowsing, :replaced_safebrowsing_daily_delta, :replaced_parental, :replaced_parental_daily_delta, COALESCE(:created_at, CURRENT_TIMESTAMP), COALESCE(:updated_at, CURRENT_TIMESTAMP)
);

-- name: GetDailyStatsByAccountAndDate :one
SELECT * FROM adguardhome_daily_stats WHERE account_id = :account_id AND date = :date LIMIT 1;

-- name: ListDailyStatsByDateRange :many
SELECT * FROM adguardhome_daily_stats WHERE account_id = :account_id AND date >= :start_date AND date <= :end_date ORDER BY date ASC;

-- name: UpdateDailyStatsCounters :exec
UPDATE adguardhome_daily_stats
SET dns_queries = :dns_queries, dns_queries_daily_delta = :dns_queries_daily_delta, blocked_filtering = :blocked_filtering, blocked_filtering_daily_delta = :blocked_filtering_daily_delta, 
    replaced_safebrowsing = :replaced_safebrowsing, replaced_safebrowsing_daily_delta = :replaced_safebrowsing_daily_delta, replaced_parental = :replaced_parental, replaced_parental_daily_delta = :replaced_parental_daily_delta, 
    updated_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: UpsertDailyStats :execresult
INSERT INTO adguardhome_daily_stats (
    account_id, date, dns_queries, dns_queries_daily_delta, blocked_filtering, 
    blocked_filtering_daily_delta, replaced_safebrowsing, replaced_safebrowsing_daily_delta, 
    replaced_parental, replaced_parental_daily_delta
) VALUES (
    :account_id, :date, :dns_queries, :dns_queries_daily_delta, :blocked_filtering, :blocked_filtering_daily_delta, :replaced_safebrowsing, :replaced_safebrowsing_daily_delta, :replaced_parental, :replaced_parental_daily_delta
)
ON CONFLICT (account_id, date) DO UPDATE SET
    dns_queries = EXCLUDED.dns_queries,
    dns_queries_daily_delta = EXCLUDED.dns_queries_daily_delta,
    blocked_filtering = EXCLUDED.blocked_filtering,
    blocked_filtering_daily_delta = EXCLUDED.blocked_filtering_daily_delta,
    replaced_safebrowsing = EXCLUDED.replaced_safebrowsing,
    replaced_safebrowsing_daily_delta = EXCLUDED.replaced_safebrowsing_daily_delta,
    replaced_parental = EXCLUDED.replaced_parental,
    replaced_parental_daily_delta = EXCLUDED.replaced_parental_daily_delta,
    updated_at = CURRENT_TIMESTAMP;

-- name: DeleteDailyStats :exec
DELETE FROM adguardhome_daily_stats WHERE id = :id;


-- name: CreateDomainTop :execresult
INSERT INTO adguardhome_domain_top (
    account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
) VALUES (
    :account_id, :domain, :count, :count_api_value, :count_last_max, :count_last_time, COALESCE(:created_at, CURRENT_TIMESTAMP), COALESCE(:updated_at, CURRENT_TIMESTAMP)
);

-- name: GetDomainTop :one
SELECT * FROM adguardhome_domain_top WHERE id = :id LIMIT 1;

-- name: GetDomainTopByAccountAndDomain :one
SELECT * FROM adguardhome_domain_top WHERE account_id = :account_id AND domain = :domain LIMIT 1;

-- name: ListDomainTopsByAccount :many
SELECT * FROM adguardhome_domain_top WHERE account_id = :account_id ORDER BY domain DESC;

-- name: ListTopDomainsByCount :many
SELECT * FROM adguardhome_domain_top WHERE account_id = :account_id ORDER BY count DESC LIMIT :req_limit;

-- name: UpdateDomainTopCounts :exec
UPDATE adguardhome_domain_top
SET count = :count, count_api_value = :count_api_value, count_last_max = :count_last_max, count_last_time = :count_last_time, updated_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: IncrementDomainTopCount :exec
UPDATE adguardhome_domain_top
SET count = count + :amount, updated_at = CURRENT_TIMESTAMP
WHERE account_id = :account_id AND domain = :domain;

-- name: DeleteDomainTop :exec
DELETE FROM adguardhome_domain_top WHERE id = :id;


-- name: CreateStatsTotal :execresult
INSERT INTO adguardhome_stats_total (
    account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time,
    created_at, updated_at
) VALUES (
    :account_id, :dns_queries, :dns_queries_api_value, :dns_queries_last_max, :dns_queries_last_time,
    :blocked_filtering, :blocked_filtering_api_value, :blocked_filtering_last_max, :blocked_filtering_last_time,
    :replaced_safebrowsing, :replaced_safebrowsing_api_value, :replaced_safebrowsing_last_max, :replaced_safebrowsing_last_time,
    :replaced_parental, :replaced_parental_api_value, :replaced_parental_last_max, :replaced_parental_last_time,
    :replaced_safesearch, :replaced_safesearch_api_value, :replaced_safesearch_last_max, :replaced_safesearch_last_time,
    COALESCE(:created_at, CURRENT_TIMESTAMP), COALESCE(:updated_at, CURRENT_TIMESTAMP)
);

-- name: GetStatsTotalByAccount :one
SELECT * FROM adguardhome_stats_total WHERE account_id = :account_id LIMIT 1;

-- name: UpdateStatsTotalByAccount :exec
UPDATE adguardhome_stats_total
SET dns_queries = :dns_queries, dns_queries_api_value = :dns_queries_api_value, dns_queries_last_max = :dns_queries_last_max, dns_queries_last_time = :dns_queries_last_time,
    blocked_filtering = :blocked_filtering, blocked_filtering_api_value = :blocked_filtering_api_value, blocked_filtering_last_max = :blocked_filtering_last_max, blocked_filtering_last_time = :blocked_filtering_last_time,
    replaced_safebrowsing = :replaced_safebrowsing, replaced_safebrowsing_api_value = :replaced_safebrowsing_api_value, replaced_safebrowsing_last_max = :replaced_safebrowsing_last_max, replaced_safebrowsing_last_time = :replaced_safebrowsing_last_time,
    replaced_parental = :replaced_parental, replaced_parental_api_value = :replaced_parental_api_value, replaced_parental_last_max = :replaced_parental_last_max, replaced_parental_last_time = :replaced_parental_last_time,
    replaced_safesearch = :replaced_safesearch, replaced_safesearch_api_value = :replaced_safesearch_api_value, replaced_safesearch_last_max = :replaced_safesearch_last_max, replaced_safesearch_last_time = :replaced_safesearch_last_time,
    updated_at = CURRENT_TIMESTAMP
WHERE account_id = :account_id;

-- name: UpsertStatsTotal :execresult
INSERT INTO adguardhome_stats_total (
    account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time
) VALUES (
    :account_id, :dns_queries, :dns_queries_api_value, :dns_queries_last_max, :dns_queries_last_time,
    :blocked_filtering, :blocked_filtering_api_value, :blocked_filtering_last_max, :blocked_filtering_last_time,
    :replaced_safebrowsing, :replaced_safebrowsing_api_value, :replaced_safebrowsing_last_max, :replaced_safebrowsing_last_time,
    :replaced_parental, :replaced_parental_api_value, :replaced_parental_last_max, :replaced_parental_last_time,
    :replaced_safesearch, :replaced_safesearch_api_value, :replaced_safesearch_last_max, :replaced_safesearch_last_time
)
ON CONFLICT (account_id) DO UPDATE SET
    dns_queries = EXCLUDED.dns_queries,
    dns_queries_api_value = EXCLUDED.dns_queries_api_value,
    dns_queries_last_max = EXCLUDED.dns_queries_last_max,
    dns_queries_last_time = EXCLUDED.dns_queries_last_time,
    blocked_filtering = EXCLUDED.blocked_filtering,
    blocked_filtering_api_value = EXCLUDED.blocked_filtering_api_value,
    blocked_filtering_last_max = EXCLUDED.blocked_filtering_last_max,
    blocked_filtering_last_time = EXCLUDED.blocked_filtering_last_time,
    replaced_safebrowsing = EXCLUDED.replaced_safebrowsing,
    replaced_safebrowsing_api_value = EXCLUDED.replaced_safebrowsing_api_value,
    replaced_safebrowsing_last_max = EXCLUDED.replaced_safebrowsing_last_max,
    replaced_safebrowsing_last_time = EXCLUDED.replaced_safebrowsing_last_time,
    replaced_parental = EXCLUDED.replaced_parental,
    replaced_parental_api_value = EXCLUDED.replaced_parental_api_value,
    replaced_parental_last_max = EXCLUDED.replaced_parental_last_max,
    replaced_parental_last_time = EXCLUDED.replaced_parental_last_time,
    replaced_safesearch = EXCLUDED.replaced_safesearch,
    replaced_safesearch_api_value = EXCLUDED.replaced_safesearch_api_value,
    replaced_safesearch_last_max = EXCLUDED.replaced_safesearch_last_max,
    replaced_safesearch_last_time = EXCLUDED.replaced_safesearch_last_time,
    updated_at = CURRENT_TIMESTAMP;

-- name: DeleteStatsTotalByAccount :exec
DELETE FROM adguardhome_stats_total WHERE account_id = :account_id;