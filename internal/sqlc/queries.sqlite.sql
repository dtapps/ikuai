-- ============================================
-- AdGuardHome Account
-- ============================================

-- name: CreateAdGuardHomeAccount :one
INSERT INTO adguardhome_account (name, base_url, username, password, version, is_online, remark)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, name, base_url, username, password, version, is_online, remark;

-- name: GetAdGuardHomeAccount :one
SELECT id, name, base_url, username, password, version, is_online, remark
FROM adguardhome_account WHERE id = ? LIMIT 1;

-- name: ListAdGuardHomeAccounts :many
SELECT id, name, base_url, username, password, version, is_online, remark
FROM adguardhome_account ORDER BY id DESC;

-- name: DeleteAdGuardHomeAccount :exec
DELETE FROM adguardhome_account WHERE id = ?;

-- name: UpdateAdGuardHomeAccount :exec
UPDATE adguardhome_account
SET name = ?, base_url = ?, username = ?, password = ?, version = ?, is_online = ?, remark = ?
WHERE id = ?;

-- ============================================
-- AdGuardHome Client Top
-- ============================================

-- name: CreateAdGuardHomeClientTop :one
INSERT INTO adguardhome_client_top (
    account_id, client_ip, count, count_api_value, count_last_max, count_last_time
) VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at;

-- name: GetAdGuardHomeClientTop :one
SELECT id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM adguardhome_client_top WHERE id = ? LIMIT 1;

-- name: ListAdGuardHomeClientTopsByAccount :many
SELECT id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM adguardhome_client_top WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteAdGuardHomeClientTop :exec
DELETE FROM adguardhome_client_top WHERE id = ?;

-- name: DeleteAdGuardHomeClientTopsByAccount :exec
DELETE FROM adguardhome_client_top WHERE account_id = ?;

-- ============================================
-- AdGuardHome Domain Top
-- ============================================

-- name: CreateAdGuardHomeDomainTop :one
INSERT INTO adguardhome_domain_top (
    account_id, domain, count, count_api_value, count_last_max, count_last_time
) VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at;

-- name: GetAdGuardHomeDomainTop :one
SELECT id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM adguardhome_domain_top WHERE id = ? LIMIT 1;

-- name: ListAdGuardHomeDomainTopsByAccount :many
SELECT id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM adguardhome_domain_top WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteAdGuardHomeDomainTop :exec
DELETE FROM adguardhome_domain_top WHERE id = ?;

-- name: DeleteAdGuardHomeDomainTopsByAccount :exec
DELETE FROM adguardhome_domain_top WHERE account_id = ?;

-- ============================================
-- AdGuardHome Daily Stats
-- ============================================

-- name: CreateAdGuardHomeDailyStats :one
INSERT INTO adguardhome_daily_stats (
    account_id, date, dns_queries, dns_queries_daily_delta,
    blocked_filtering, blocked_filtering_daily_delta,
    replaced_safebrowsing, replaced_safebrowsing_daily_delta,
    replaced_parental, replaced_parental_daily_delta
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, date, dns_queries, dns_queries_daily_delta,
    blocked_filtering, blocked_filtering_daily_delta,
    replaced_safebrowsing, replaced_safebrowsing_daily_delta,
    replaced_parental, replaced_parental_daily_delta, created_at, updated_at;

-- name: GetAdGuardHomeDailyStats :one
SELECT id, account_id, date, dns_queries, dns_queries_daily_delta,
    blocked_filtering, blocked_filtering_daily_delta,
    replaced_safebrowsing, replaced_safebrowsing_daily_delta,
    replaced_parental, replaced_parental_daily_delta, created_at, updated_at
FROM adguardhome_daily_stats WHERE id = ? LIMIT 1;

-- name: ListAdGuardHomeDailyStatsByAccount :many
SELECT id, account_id, date, dns_queries, dns_queries_daily_delta,
    blocked_filtering, blocked_filtering_daily_delta,
    replaced_safebrowsing, replaced_safebrowsing_daily_delta,
    replaced_parental, replaced_parental_daily_delta, created_at, updated_at
FROM adguardhome_daily_stats WHERE account_id = ? ORDER BY date DESC;

-- name: DeleteAdGuardHomeDailyStats :exec
DELETE FROM adguardhome_daily_stats WHERE id = ?;

-- name: DeleteAdGuardHomeDailyStatsByAccount :exec
DELETE FROM adguardhome_daily_stats WHERE account_id = ?;

-- ============================================
-- AdGuardHome Stats Total
-- ============================================

-- name: CreateAdGuardHomeStatsTotal :one
INSERT INTO adguardhome_stats_total (
    account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time,
    created_at, updated_at;

-- name: GetAdGuardHomeStatsTotal :one
SELECT id, account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time,
    created_at, updated_at
FROM adguardhome_stats_total WHERE id = ? LIMIT 1;

-- name: ListAdGuardHomeStatsTotalsByAccount :many
SELECT id, account_id, dns_queries, dns_queries_api_value, dns_queries_last_max, dns_queries_last_time,
    blocked_filtering, blocked_filtering_api_value, blocked_filtering_last_max, blocked_filtering_last_time,
    replaced_safebrowsing, replaced_safebrowsing_api_value, replaced_safebrowsing_last_max, replaced_safebrowsing_last_time,
    replaced_parental, replaced_parental_api_value, replaced_parental_last_max, replaced_parental_last_time,
    replaced_safesearch, replaced_safesearch_api_value, replaced_safesearch_last_max, replaced_safesearch_last_time,
    created_at, updated_at
FROM adguardhome_stats_total WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteAdGuardHomeStatsTotal :exec
DELETE FROM adguardhome_stats_total WHERE id = ?;

-- name: DeleteAdGuardHomeStatsTotalsByAccount :exec
DELETE FROM adguardhome_stats_total WHERE account_id = ?;

-- ============================================
-- iKuai Account
-- ============================================

-- name: CreateIkuaiAccount :one
INSERT INTO ikuai_account (name, base_url, username, password, version, is_online, remark)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, name, base_url, username, password, version, is_online, remark;

-- name: GetIkuaiAccount :one
SELECT id, name, base_url, username, password, version, is_online, remark
FROM ikuai_account WHERE id = ? LIMIT 1;

-- name: ListIkuaiAccounts :many
SELECT id, name, base_url, username, password, version, is_online, remark
FROM ikuai_account ORDER BY id DESC;

-- name: DeleteIkuaiAccount :exec
DELETE FROM ikuai_account WHERE id = ?;

-- name: UpdateIkuaiAccount :exec
UPDATE ikuai_account
SET name = ?, base_url = ?, username = ?, password = ?, version = ?, is_online = ?, remark = ?
WHERE id = ?;

-- ============================================
-- iKuai DNS Cache
-- ============================================

-- name: CreateIkuaiDnsDnsCache :one
INSERT INTO ikuai_dns_dns_cache (
    account_id, date, hit, hit_daily_delta, miss, miss_daily_delta, request, request_daily_delta
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, date, hit, hit_daily_delta, miss, miss_daily_delta, request, request_daily_delta, created_at, updated_at;

-- name: GetIkuaiDnsDnsCache :one
SELECT id, account_id, date, hit, hit_daily_delta, miss, miss_daily_delta, request, request_daily_delta, created_at, updated_at
FROM ikuai_dns_dns_cache WHERE id = ? LIMIT 1;

-- name: ListIkuaiDnsDnsCachesByAccount :many
SELECT id, account_id, date, hit, hit_daily_delta, miss, miss_daily_delta, request, request_daily_delta, created_at, updated_at
FROM ikuai_dns_dns_cache WHERE account_id = ? ORDER BY date DESC;

-- name: DeleteIkuaiDnsDnsCache :exec
DELETE FROM ikuai_dns_dns_cache WHERE id = ?;

-- name: DeleteIkuaiDnsDnsCachesByAccount :exec
DELETE FROM ikuai_dns_dns_cache WHERE account_id = ?;

-- ============================================
-- iKuai DNS Cache Total
-- ============================================

-- name: CreateIkuaiDnsDnsCacheTotal :one
INSERT INTO ikuai_dns_dns_cache_total (
    account_id, hit, hit_api_value, hit_last_max, hit_last_time,
    miss, miss_api_value, miss_last_max, miss_last_time,
    request, request_api_value, request_last_max, request_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, hit, hit_api_value, hit_last_max, hit_last_time,
    miss, miss_api_value, miss_last_max, miss_last_time,
    request, request_api_value, request_last_max, request_last_time, created_at, updated_at;

-- name: GetIkuaiDnsDnsCacheTotal :one
SELECT id, account_id, hit, hit_api_value, hit_last_max, hit_last_time,
    miss, miss_api_value, miss_last_max, miss_last_time,
    request, request_api_value, request_last_max, request_last_time, created_at, updated_at
FROM ikuai_dns_dns_cache_total WHERE id = ? LIMIT 1;

-- name: ListIkuaiDnsDnsCacheTotalsByAccount :many
SELECT id, account_id, hit, hit_api_value, hit_last_max, hit_last_time,
    miss, miss_api_value, miss_last_max, miss_last_time,
    request, request_api_value, request_last_max, request_last_time, created_at, updated_at
FROM ikuai_dns_dns_cache_total WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiDnsDnsCacheTotal :exec
DELETE FROM ikuai_dns_dns_cache_total WHERE id = ?;

-- name: DeleteIkuaiDnsDnsCacheTotalsByAccount :exec
DELETE FROM ikuai_dns_dns_cache_total WHERE account_id = ?;

-- ============================================
-- iKuai Homepage Wan Stat
-- ============================================

-- name: CreateIkuaiHomepageWanStat :one
INSERT INTO ikuai_homepage_wan_stat (
    account_id, interface, parent_interface, ip_addr, gateway, internet, auto_switch, result, errmsg, comment, isp, rtt,
    total, total_api_value, total_last_max, total_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, interface, parent_interface, ip_addr, gateway, internet, auto_switch, result, errmsg, comment, isp, rtt,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at;

-- name: GetIkuaiHomepageWanStat :one
SELECT id, account_id, interface, parent_interface, ip_addr, gateway, internet, auto_switch, result, errmsg, comment, isp, rtt,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at
FROM ikuai_homepage_wan_stat WHERE id = ? LIMIT 1;

-- name: ListIkuaiHomepageWanStatsByAccount :many
SELECT id, account_id, interface, parent_interface, ip_addr, gateway, internet, auto_switch, result, errmsg, comment, isp, rtt,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at
FROM ikuai_homepage_wan_stat WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiHomepageWanStat :exec
DELETE FROM ikuai_homepage_wan_stat WHERE id = ?;

-- name: DeleteIkuaiHomepageWanStatsByAccount :exec
DELETE FROM ikuai_homepage_wan_stat WHERE account_id = ?;

-- ============================================
-- iKuai IPv6 Stream
-- ============================================

-- name: CreateIkuaiIpv6Stream :one
INSERT INTO ikuai_ipv6_stream (
    account_id, interface, total_upload, total_upload_api_value, total_upload_last_max, total_upload_last_time,
    total_download, total_download_api_value, total_download_last_max, total_download_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, interface, total_upload, total_upload_api_value, total_upload_last_max, total_upload_last_time,
    total_download, total_download_api_value, total_download_last_max, total_download_last_time, created_at, updated_at;

-- name: GetIkuaiIpv6Stream :one
SELECT id, account_id, interface, total_upload, total_upload_api_value, total_upload_last_max, total_upload_last_time,
    total_download, total_download_api_value, total_download_last_max, total_download_last_time, created_at, updated_at
FROM ikuai_ipv6_stream WHERE id = ? LIMIT 1;

-- name: ListIkuaiIpv6StreamsByAccount :many
SELECT id, account_id, interface, total_upload, total_upload_api_value, total_upload_last_max, total_upload_last_time,
    total_download, total_download_api_value, total_download_last_max, total_download_last_time, created_at, updated_at
FROM ikuai_ipv6_stream WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiIpv6Stream :exec
DELETE FROM ikuai_ipv6_stream WHERE id = ?;

-- name: DeleteIkuaiIpv6StreamsByAccount :exec
DELETE FROM ikuai_ipv6_stream WHERE account_id = ?;

-- ============================================
-- iKuai Monitor App Flow Proto3 List
-- ============================================

-- name: CreateIkuaiMonitorAppFlowProto3List :one
INSERT INTO ikuai_monitor_app_flow_proto3_list (
    account_id, appid, appname, proto1_id, proto1_name, proto2_id, proto2_name,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    total, total_api_value, total_last_max, total_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, appid, appname, proto1_id, proto1_name, proto2_id, proto2_name,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at;

-- name: GetIkuaiMonitorAppFlowProto3List :one
SELECT id, account_id, appid, appname, proto1_id, proto1_name, proto2_id, proto2_name,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at
FROM ikuai_monitor_app_flow_proto3_list WHERE id = ? LIMIT 1;

-- name: ListIkuaiMonitorAppFlowProto3ListsByAccount :many
SELECT id, account_id, appid, appname, proto1_id, proto1_name, proto2_id, proto2_name,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    total, total_api_value, total_last_max, total_last_time, created_at, updated_at
FROM ikuai_monitor_app_flow_proto3_list WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiMonitorAppFlowProto3List :exec
DELETE FROM ikuai_monitor_app_flow_proto3_list WHERE id = ?;

-- name: DeleteIkuaiMonitorAppFlowProto3ListsByAccount :exec
DELETE FROM ikuai_monitor_app_flow_proto3_list WHERE account_id = ?;

-- ============================================
-- iKuai Monitor Iface Iface Stream
-- ============================================

-- name: CreateIkuaiMonitorIfaceIfaceStream :one
INSERT INTO ikuai_monitor_iface_iface_stream (
    account_id, interface, ip_addr, total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, interface, ip_addr, total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time, created_at, updated_at;

-- name: GetIkuaiMonitorIfaceIfaceStream :one
SELECT id, account_id, interface, ip_addr, total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time, created_at, updated_at
FROM ikuai_monitor_iface_iface_stream WHERE id = ? LIMIT 1;

-- name: ListIkuaiMonitorIfaceIfaceStreamsByAccount :many
SELECT id, account_id, interface, ip_addr, total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time, created_at, updated_at
FROM ikuai_monitor_iface_iface_stream WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiMonitorIfaceIfaceStream :exec
DELETE FROM ikuai_monitor_iface_iface_stream WHERE id = ?;

-- name: DeleteIkuaiMonitorIfaceIfaceStreamsByAccount :exec
DELETE FROM ikuai_monitor_iface_iface_stream WHERE account_id = ?;

-- ============================================
-- iKuai Monitor Lanip
-- ============================================

-- name: CreateIkuaiMonitorLanip :one
INSERT INTO ikuai_monitor_lanip (
    account_id, termname, ip_addr, link_addr, ip_version, mac, interface,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    today_total, today_total_api_value, today_total_last_max, today_total_last_time,
    uptime, logout_time, client_type, client_typeid, client_vendor, client_model
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, termname, ip_addr, link_addr, ip_version, mac, interface,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    today_total, today_total_api_value, today_total_last_max, today_total_last_time,
    uptime, logout_time, client_type, client_typeid, client_vendor, client_model, created_at, updated_at;

-- name: GetIkuaiMonitorLanip :one
SELECT id, account_id, termname, ip_addr, link_addr, ip_version, mac, interface,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    today_total, today_total_api_value, today_total_last_max, today_total_last_time,
    uptime, logout_time, client_type, client_typeid, client_vendor, client_model, created_at, updated_at
FROM ikuai_monitor_lanip WHERE id = ? LIMIT 1;

-- name: ListIkuaiMonitorLanipsByAccount :many
SELECT id, account_id, termname, ip_addr, link_addr, ip_version, mac, interface,
    total_up, total_up_api_value, total_up_last_max, total_up_last_time,
    total_down, total_down_api_value, total_down_last_max, total_down_last_time,
    today_total, today_total_api_value, today_total_last_max, today_total_last_time,
    uptime, logout_time, client_type, client_typeid, client_vendor, client_model, created_at, updated_at
FROM ikuai_monitor_lanip WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteIkuaiMonitorLanip :exec
DELETE FROM ikuai_monitor_lanip WHERE id = ?;

-- name: DeleteIkuaiMonitorLanipsByAccount :exec
DELETE FROM ikuai_monitor_lanip WHERE account_id = ?;

-- ============================================
-- iKuai Monitor System Load
-- ============================================

-- name: CreateIkuaiMonitorSystemLoad :one
INSERT INTO ikuai_monitor_system_load (
    account_id, date, rx_packages, tx_packages, total_packages, total_packages_daily_delta,
    max_upload, max_download, conn_num, conn_num_daily_delta, on_terminal, on_terminal_daily_delta
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, date, rx_packages, tx_packages, total_packages, total_packages_daily_delta,
    max_upload, max_download, conn_num, conn_num_daily_delta, on_terminal, on_terminal_daily_delta, created_at, updated_at;

-- name: GetIkuaiMonitorSystemLoad :one
SELECT id, account_id, date, rx_packages, tx_packages, total_packages, total_packages_daily_delta,
    max_upload, max_download, conn_num, conn_num_daily_delta, on_terminal, on_terminal_daily_delta, created_at, updated_at
FROM ikuai_monitor_system_load WHERE id = ? LIMIT 1;

-- name: ListIkuaiMonitorSystemLoadsByAccount :many
SELECT id, account_id, date, rx_packages, tx_packages, total_packages, total_packages_daily_delta,
    max_upload, max_download, conn_num, conn_num_daily_delta, on_terminal, on_terminal_daily_delta, created_at, updated_at
FROM ikuai_monitor_system_load WHERE account_id = ? ORDER BY date DESC;

-- name: DeleteIkuaiMonitorSystemLoad :exec
DELETE FROM ikuai_monitor_system_load WHERE id = ?;

-- name: DeleteIkuaiMonitorSystemLoadsByAccount :exec
DELETE FROM ikuai_monitor_system_load WHERE account_id = ?;

-- ============================================
-- Monitor Metric Raw
-- ============================================

-- name: CreateMonitorMetricRaw :one
INSERT INTO monitor_metric_raw (account_id, time, metric_type, sub_type, identifier, value)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, account_id, time, metric_type, sub_type, identifier, value, created_at;

-- name: GetMonitorMetricRaw :one
SELECT id, account_id, time, metric_type, sub_type, identifier, value, created_at
FROM monitor_metric_raw WHERE id = ? LIMIT 1;

-- name: ListMonitorMetricRawsByAccount :many
SELECT id, account_id, time, metric_type, sub_type, identifier, value, created_at
FROM monitor_metric_raw WHERE account_id = ? ORDER BY time DESC;

-- name: DeleteMonitorMetricRaw :exec
DELETE FROM monitor_metric_raw WHERE id = ?;

-- name: DeleteMonitorMetricRawsByAccount :exec
DELETE FROM monitor_metric_raw WHERE account_id = ?;

-- ============================================
-- SmartDNS Account
-- ============================================

-- name: CreateSmartDnsAccount :one
INSERT INTO smart_dns_account (name, base_url, username, password, version, is_online, remark)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, name, base_url, username, password, version, is_online, remark;

-- name: GetSmartDnsAccount :one
SELECT id, name, base_url, username, password, version, is_online, remark
FROM smart_dns_account WHERE id = ? LIMIT 1;

-- name: ListSmartDnsAccounts :many
SELECT id, name, base_url, username, password, version, is_online, remark
FROM smart_dns_account ORDER BY id DESC;

-- name: DeleteSmartDnsAccount :exec
DELETE FROM smart_dns_account WHERE id = ?;

-- name: UpdateSmartDnsAccount :exec
UPDATE smart_dns_account
SET name = ?, base_url = ?, username = ?, password = ?, version = ?, is_online = ?, remark = ?
WHERE id = ?;

-- ============================================
-- SmartDNS Client Top
-- ============================================

-- name: CreateSmartDnsClientTop :one
INSERT INTO smart_dns_client_top (
    account_id, client_ip, count, count_api_value, count_last_max, count_last_time
) VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at;

-- name: GetSmartDnsClientTop :one
SELECT id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM smart_dns_client_top WHERE id = ? LIMIT 1;

-- name: ListSmartDnsClientTopsByAccount :many
SELECT id, account_id, client_ip, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM smart_dns_client_top WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteSmartDnsClientTop :exec
DELETE FROM smart_dns_client_top WHERE id = ?;

-- name: DeleteSmartDnsClientTopsByAccount :exec
DELETE FROM smart_dns_client_top WHERE account_id = ?;

-- ============================================
-- SmartDNS Domain Top
-- ============================================

-- name: CreateSmartDnsDomainTop :one
INSERT INTO smart_dns_domain_top (
    account_id, domain, count, count_api_value, count_last_max, count_last_time
) VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at;

-- name: GetSmartDnsDomainTop :one
SELECT id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM smart_dns_domain_top WHERE id = ? LIMIT 1;

-- name: ListSmartDnsDomainTopsByAccount :many
SELECT id, account_id, domain, count, count_api_value, count_last_max, count_last_time, created_at, updated_at
FROM smart_dns_domain_top WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteSmartDnsDomainTop :exec
DELETE FROM smart_dns_domain_top WHERE id = ?;

-- name: DeleteSmartDnsDomainTopsByAccount :exec
DELETE FROM smart_dns_domain_top WHERE account_id = ?;

-- ============================================
-- SmartDNS Daily Stats
-- ============================================

-- name: CreateSmartDnsDailyStats :one
INSERT INTO smartdns_daily_stats (account_id, date, query_count, query_count_daily_delta)
VALUES (?, ?, ?, ?)
RETURNING id, account_id, date, query_count, query_count_daily_delta, created_at, updated_at;

-- name: GetSmartDnsDailyStats :one
SELECT id, account_id, date, query_count, query_count_daily_delta, created_at, updated_at
FROM smartdns_daily_stats WHERE id = ? LIMIT 1;

-- name: ListSmartDnsDailyStatsByAccount :many
SELECT id, account_id, date, query_count, query_count_daily_delta, created_at, updated_at
FROM smartdns_daily_stats WHERE account_id = ? ORDER BY date DESC;

-- name: DeleteSmartDnsDailyStats :exec
DELETE FROM smartdns_daily_stats WHERE id = ?;

-- name: DeleteSmartDnsDailyStatsByAccount :exec
DELETE FROM smartdns_daily_stats WHERE account_id = ?;

-- ============================================
-- SmartDNS Stats Total
-- ============================================

-- name: CreateSmartDnsStatsTotal :one
INSERT INTO smartdns_stats_total (
    account_id, total_query_count, total_query_count_api_value, total_query_count_last_max, total_query_count_last_time,
    block_query_count, block_query_count_api_value, block_query_count_last_max, block_query_count_last_time,
    cache_hit_rate, cache_hit_rate_api_value, cache_hit_rate_last_max, cache_hit_rate_last_time,
    cache_number, cache_number_api_value, cache_number_last_max, cache_number_last_time,
    cache_memory_size, cache_memory_size_api_value, cache_memory_size_last_max, cache_memory_size_last_time,
    avg_query_time, avg_query_time_api_value, avg_query_time_last_max, avg_query_time_last_time
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, account_id, total_query_count, total_query_count_api_value, total_query_count_last_max, total_query_count_last_time,
    block_query_count, block_query_count_api_value, block_query_count_last_max, block_query_count_last_time,
    cache_hit_rate, cache_hit_rate_api_value, cache_hit_rate_last_max, cache_hit_rate_last_time,
    cache_number, cache_number_api_value, cache_number_last_max, cache_number_last_time,
    cache_memory_size, cache_memory_size_api_value, cache_memory_size_last_max, cache_memory_size_last_time,
    avg_query_time, avg_query_time_api_value, avg_query_time_last_max, avg_query_time_last_time, created_at, updated_at;

-- name: GetSmartDnsStatsTotal :one
SELECT id, account_id, total_query_count, total_query_count_api_value, total_query_count_last_max, total_query_count_last_time,
    block_query_count, block_query_count_api_value, block_query_count_last_max, block_query_count_last_time,
    cache_hit_rate, cache_hit_rate_api_value, cache_hit_rate_last_max, cache_hit_rate_last_time,
    cache_number, cache_number_api_value, cache_number_last_max, cache_number_last_time,
    cache_memory_size, cache_memory_size_api_value, cache_memory_size_last_max, cache_memory_size_last_time,
    avg_query_time, avg_query_time_api_value, avg_query_time_last_max, avg_query_time_last_time, created_at, updated_at
FROM smartdns_stats_total WHERE id = ? LIMIT 1;

-- name: ListSmartDnsStatsTotalsByAccount :many
SELECT id, account_id, total_query_count, total_query_count_api_value, total_query_count_last_max, total_query_count_last_time,
    block_query_count, block_query_count_api_value, block_query_count_last_max, block_query_count_last_time,
    cache_hit_rate, cache_hit_rate_api_value, cache_hit_rate_last_max, cache_hit_rate_last_time,
    cache_number, cache_number_api_value, cache_number_last_max, cache_number_last_time,
    cache_memory_size, cache_memory_size_api_value, cache_memory_size_last_max, cache_memory_size_last_time,
    avg_query_time, avg_query_time_api_value, avg_query_time_last_max, avg_query_time_last_time, created_at, updated_at
FROM smartdns_stats_total WHERE account_id = ? ORDER BY created_at DESC;

-- name: DeleteSmartDnsStatsTotal :exec
DELETE FROM smartdns_stats_total WHERE id = ?;

-- name: DeleteSmartDnsStatsTotalsByAccount :exec
DELETE FROM smartdns_stats_total WHERE account_id = ?;
