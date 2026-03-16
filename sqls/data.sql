create table account
(
    id        integer            not null
        primary key autoincrement,
    name      text               not null,
    base_url  text               not null,
    username  text               not null,
    password  text               not null,
    is_online bool default false not null,
    remark    text
);

create table dns_dns_cache
(
    id                  integer           not null
        primary key autoincrement,
    created_at          datetime          not null,
    updated_at          datetime          not null,
    date                date              not null,
    hit                 integer default 0 not null,
    hit_api_value       integer default 0 not null,
    hit_daily_delta     integer default 0 not null,
    miss                integer default 0 not null,
    miss_api_value      integer default 0 not null,
    miss_daily_delta    integer default 0 not null,
    request             integer default 0 not null,
    request_api_value   integer default 0 not null,
    request_daily_delta integer default 0 not null,
    account_id          integer           not null
        constraint dns_dns_cache_account_dns_dns_caches
            references account
            on delete cascade
);

create table dns_dns_cache_total
(
    id                integer           not null
        primary key autoincrement,
    created_at        datetime          not null,
    updated_at        datetime          not null,
    hit               integer default 0 not null,
    hit_api_value     integer default 0 not null,
    miss              integer default 0 not null,
    miss_api_value    integer default 0 not null,
    request           integer default 0 not null,
    request_api_value integer default 0 not null,
    account_id        integer           not null
        constraint dns_dns_cache_total_account_dns_dns_cache_totals
            references account
            on delete cascade
);

create table homepage_wan_stat
(
    id               integer           not null
        primary key autoincrement,
    created_at       datetime          not null,
    updated_at       datetime          not null,
    interface        text              not null,
    parent_interface text,
    ip_addr          text,
    gateway          text,
    internet         text,
    auto_switch      text,
    result           text,
    errmsg           text,
    comment          text,
    isp              text,
    rtt              real    default 0 not null,
    total            integer default 0 not null,
    total_api_value  integer default 0 not null,
    account_id       integer           not null
        constraint homepage_wan_stat_account_homepage_wan_stats
            references account
            on delete cascade
);

create table ipv6_stream
(
    id                       integer           not null
        primary key autoincrement,
    created_at               datetime          not null,
    updated_at               datetime          not null,
    interface                text              not null,
    conn                     integer default 0 not null,
    total_upload             integer default 0 not null,
    total_upload_api_value   integer default 0 not null,
    total_download           integer default 0 not null,
    total_download_api_value integer default 0 not null,
    account_id               integer           not null
        constraint ipv6_stream_account_ipv6_streams
            references account
            on delete cascade
);

create table monitor_app_flow_proto3_list
(
    id                   integer           not null
        primary key autoincrement,
    created_at           datetime          not null,
    updated_at           datetime          not null,
    appid                integer           not null,
    appname              text,
    proto1_id            text              not null,
    proto1_name          text,
    proto2_id            text              not null,
    proto2_name          text,
    conn_cnt             integer default 0 not null,
    total_up             integer default 0 not null,
    total_up_api_value   integer default 0 not null,
    total_down           integer default 0 not null,
    total_down_api_value integer default 0 not null,
    total                integer default 0 not null,
    total_api_value      integer default 0 not null,
    account_id           integer           not null
        constraint monitor_app_flow_proto3_list_ac_ee1cd9ecdfd333ade2a30d9ff7c0455c
            references account
            on delete cascade
);

create table monitor_iface_iface_stream
(
    id                   integer           not null
        primary key autoincrement,
    created_at           datetime          not null,
    updated_at           datetime          not null,
    interface            text              not null,
    ip_addr              text,
    connect_num          integer default 0 not null,
    total_up             integer default 0 not null,
    total_up_api_value   integer default 0 not null,
    total_down           integer default 0 not null,
    total_down_api_value integer default 0 not null,
    account_id           integer           not null
        constraint monitor_iface_iface_stream_account_monitor_iface_iface_streams
            references account
            on delete cascade
);

create table monitor_system_conn_num
(
    id                   integer           not null
        primary key autoincrement,
    created_at           datetime          not null,
    updated_at           datetime          not null,
    date                 date              not null,
    conn_num             integer default 0 not null,
    conn_num_daily_delta integer default 0 not null,
    account_id           integer           not null
        constraint monitor_system_conn_num_account_monitor_system_conn_nums
            references account
            on delete cascade
);

create table monitor_system_on_terminal
(
    id                      integer           not null
        primary key autoincrement,
    created_at              datetime          not null,
    updated_at              datetime          not null,
    date                    date              not null,
    on_terminal             integer default 0 not null,
    on_terminal_daily_delta integer default 0 not null,
    account_id              integer           not null
        constraint monitor_system_on_terminal_account_monitor_system_on_terminals
            references account
            on delete cascade
);

create table monitor_system_rate_stat
(
    id                         integer           not null
        primary key autoincrement,
    created_at                 datetime          not null,
    updated_at                 datetime          not null,
    date                       date              not null,
    rx_packages                integer default 0 not null,
    tx_packages                integer default 0 not null,
    total_packages             integer default 0 not null,
    total_packages_daily_delta integer default 0 not null,
    max_upload                 integer default 0 not null,
    max_download               integer default 0 not null,
    account_id                 integer           not null
        constraint monitor_system_rate_stat_account_monitor_system_rate_stats
            references account
            on delete cascade
);

create table smart_dns_account
(
    id        integer            not null
        primary key autoincrement,
    name      text               not null,
    base_url  text               not null,
    username  text               not null,
    password  text               not null,
    is_online bool default false not null,
    remark    text
);

create table smart_dns_client_top
(
    id                    integer           not null
        primary key autoincrement,
    created_at            datetime          not null,
    updated_at            datetime          not null,
    client_ip             text              not null,
    query_count           integer default 0 not null,
    query_count_api_value integer default 0 not null,
    timestamp_start       datetime          not null,
    timestamp_end         datetime          not null,
    account_id            integer           not null
        constraint smart_dns_client_top_smart_dns_account_client_tops
            references smart_dns_account
            on delete cascade
);

create table smart_dns_dns_query
(
    id                      integer           not null
        primary key autoincrement,
    created_at              datetime          not null,
    updated_at              datetime          not null,
    date                    date              not null,
    query_count             integer default 0 not null,
    query_count_api_value   integer default 0 not null,
    query_count_daily_delta integer default 0 not null,
    account_id              integer           not null
        constraint smart_dns_dns_query_smart_dns_account_dns_queries
            references smart_dns_account
            on delete cascade
);

create table smart_dns_domain_top
(
    id                    integer           not null
        primary key autoincrement,
    created_at            datetime          not null,
    updated_at            datetime          not null,
    domain                text              not null,
    query_count           integer default 0 not null,
    query_count_api_value integer default 0 not null,
    timestamp_start       datetime          not null,
    timestamp_end         datetime          not null,
    account_id            integer           not null
        constraint smart_dns_domain_top_smart_dns_account_domain_tops
            references smart_dns_account
            on delete cascade
);

create table sqlite_master
(
    type     TEXT,
    name     TEXT,
    tbl_name TEXT,
    rootpage INT,
    sql      TEXT
);

create table sqlite_sequence
(
    name,
    seq
);

