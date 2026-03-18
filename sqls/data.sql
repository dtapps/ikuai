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

create table adguardhome_account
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

create table adguardhome_client_top
(
    id              integer           not null
        primary key autoincrement,
    created_at      datetime          not null,
    updated_at      datetime          not null,
    client_ip       text              not null,
    count           integer default 0 not null,
    count_api_value integer default 0 not null,
    count_last_max  integer default 0 not null,
    count_last_time datetime,
    account_id      integer           not null
        constraint adguardhome_client_top_adguardhome_account_client_tops
            references adguardhome_account
            on delete cascade
);

create index adguardhomeclienttop_account_id_client_ip
    on adguardhome_client_top (account_id, client_ip);

create index adguardhomeclienttop_client_ip
    on adguardhome_client_top (client_ip desc);

create index adguardhomeclienttop_created_at
    on adguardhome_client_top (created_at desc);

create table adguardhome_dns_query
(
    id                integer           not null
        primary key autoincrement,
    created_at        datetime          not null,
    updated_at        datetime          not null,
    date              date              not null,
    count             integer default 0 not null,
    count_daily_delta integer default 0 not null,
    account_id        integer           not null
        constraint adguardhome_dns_query_adguardhome_account_dns_queries
            references adguardhome_account
            on delete cascade
);

create index adguardhomednsquery_account_id_date
    on adguardhome_dns_query (account_id, date);

create index adguardhomednsquery_created_at
    on adguardhome_dns_query (created_at desc);

create index adguardhomednsquery_date
    on adguardhome_dns_query (date desc);

create table adguardhome_domain_top
(
    id              integer           not null
        primary key autoincrement,
    created_at      datetime          not null,
    updated_at      datetime          not null,
    domain          text              not null,
    count           integer default 0 not null,
    count_api_value integer default 0 not null,
    count_last_max  integer default 0 not null,
    count_last_time datetime,
    account_id      integer           not null
        constraint adguardhome_domain_top_adguardhome_account_domain_tops
            references adguardhome_account
            on delete cascade
);

create index adguardhomedomaintop_account_id_domain
    on adguardhome_domain_top (account_id, domain);

create index adguardhomedomaintop_created_at
    on adguardhome_domain_top (created_at desc);

create index adguardhomedomaintop_domain
    on adguardhome_domain_top (domain desc);

create table dns_dns_cache
(
    id                  integer           not null
        primary key autoincrement,
    created_at          datetime          not null,
    updated_at          datetime          not null,
    date                date              not null,
    hit                 integer default 0 not null,
    hit_daily_delta     integer default 0 not null,
    miss                integer default 0 not null,
    miss_daily_delta    integer default 0 not null,
    request             integer default 0 not null,
    request_daily_delta integer default 0 not null,
    account_id          integer           not null
        constraint dns_dns_cache_account_dns_dns_caches
            references account
            on delete cascade
);

create index dnsdnscache_account_id_date
    on dns_dns_cache (account_id, date);

create index dnsdnscache_created_at
    on dns_dns_cache (created_at desc);

create index dnsdnscache_date
    on dns_dns_cache (date desc);

create table dns_dns_cache_total
(
    id                integer           not null
        primary key autoincrement,
    created_at        datetime          not null,
    updated_at        datetime          not null,
    hit               integer default 0 not null,
    hit_api_value     integer default 0 not null,
    hit_last_max      integer default 0 not null,
    hit_last_time     datetime,
    miss              integer default 0 not null,
    miss_api_value    integer default 0 not null,
    miss_last_max     integer default 0 not null,
    miss_last_time    datetime,
    request           integer default 0 not null,
    request_api_value integer default 0 not null,
    request_last_max  integer default 0 not null,
    request_last_time datetime,
    account_id        integer           not null
        constraint dns_dns_cache_total_account_dns_dns_cache_totals
            references account
            on delete cascade
);

create index dnsdnscachetotal_created_at
    on dns_dns_cache_total (created_at desc);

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
    total_last_max   integer default 0 not null,
    total_last_time  datetime,
    account_id       integer           not null
        constraint homepage_wan_stat_account_homepage_wan_stats
            references account
            on delete cascade
);

create index homepagewanstat_account_id_interface
    on homepage_wan_stat (account_id, interface);

create index homepagewanstat_created_at
    on homepage_wan_stat (created_at desc);

create index homepagewanstat_interface
    on homepage_wan_stat (interface desc);

create table ipv6_stream
(
    id                       integer           not null
        primary key autoincrement,
    created_at               datetime          not null,
    updated_at               datetime          not null,
    interface                text              not null,
    total_upload             integer default 0 not null,
    total_upload_api_value   integer default 0 not null,
    total_upload_last_max    integer default 0 not null,
    total_upload_last_time   datetime,
    total_download           integer default 0 not null,
    total_download_api_value integer default 0 not null,
    total_download_last_max  integer default 0 not null,
    total_download_last_time datetime,
    account_id               integer           not null
        constraint ipv6_stream_account_ipv6_streams
            references account
            on delete cascade
);

create index ipv6stream_account_id_interface
    on ipv6_stream (account_id, interface);

create index ipv6stream_created_at
    on ipv6_stream (created_at desc);

create index ipv6stream_interface
    on ipv6_stream (interface desc);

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
    total_up             integer default 0 not null,
    total_up_api_value   integer default 0 not null,
    total_up_last_max    integer default 0 not null,
    total_up_last_time   datetime,
    total_down           integer default 0 not null,
    total_down_api_value integer default 0 not null,
    total_down_last_max  integer default 0 not null,
    total_down_last_time datetime,
    total                integer default 0 not null,
    total_api_value      integer default 0 not null,
    total_last_max       integer default 0 not null,
    total_last_time      datetime,
    account_id           integer           not null
        constraint monitor_app_flow_proto3_list_ac_ee1cd9ecdfd333ade2a30d9ff7c0455c
            references account
            on delete cascade
);

create index monitorappflowproto3list_account_id_appid_proto1_id_proto2_id
    on monitor_app_flow_proto3_list (account_id, appid, proto1_id, proto2_id);

create index monitorappflowproto3list_appid_proto1_id_proto2_id
    on monitor_app_flow_proto3_list (appid, proto1_id, proto2_id);

create index monitorappflowproto3list_created_at
    on monitor_app_flow_proto3_list (created_at desc);

create table monitor_iface_iface_stream
(
    id                   integer           not null
        primary key autoincrement,
    created_at           datetime          not null,
    updated_at           datetime          not null,
    interface            text              not null,
    ip_addr              text,
    total_up             integer default 0 not null,
    total_up_api_value   integer default 0 not null,
    total_up_last_max    integer default 0 not null,
    total_up_last_time   datetime,
    total_down           integer default 0 not null,
    total_down_api_value integer default 0 not null,
    total_down_last_max  integer default 0 not null,
    total_down_last_time datetime,
    account_id           integer           not null
        constraint monitor_iface_iface_stream_account_monitor_iface_iface_streams
            references account
            on delete cascade
);

create index monitorifaceifacestream_account_id_interface
    on monitor_iface_iface_stream (account_id, interface);

create index monitorifaceifacestream_created_at
    on monitor_iface_iface_stream (created_at desc);

create index monitorifaceifacestream_interface
    on monitor_iface_iface_stream (interface desc);

create table monitor_lanip
(
    id                    integer             not null
        primary key autoincrement,
    created_at            datetime            not null,
    updated_at            datetime            not null,
    termname              text,
    ip_addr               text,
    ip_version            text    default '4' not null,
    mac                   text                not null,
    interface             text,
    total_up              integer default 0   not null,
    total_up_api_value    integer default 0   not null,
    total_up_last_max     integer default 0   not null,
    total_up_last_time    datetime,
    total_down            integer default 0   not null,
    total_down_api_value  integer default 0   not null,
    total_down_last_max   integer default 0   not null,
    total_down_last_time  datetime,
    today_total           integer default 0   not null,
    today_total_api_value integer default 0   not null,
    today_total_last_max  integer default 0   not null,
    today_total_last_time datetime,
    uptime                datetime,
    logout_time           datetime,
    client_type           text,
    client_typeid         integer,
    client_vendor         text,
    client_model          text,
    account_id            integer             not null
        constraint monitor_lanip_account_monitor_lanips
            references account
            on delete cascade,
    link_addr             text
);

create index monitorlanip_account_id_mac_ip_version
    on monitor_lanip (account_id, mac, ip_version);

create index monitorlanip_created_at
    on monitor_lanip (created_at desc);

create index monitorlanip_mac_ip_version
    on monitor_lanip (mac, ip_version);

create table monitor_metric_raw
(
    id          integer           not null
        primary key autoincrement,
    created_at  datetime          not null,
    account_id  integer           not null,
    time        datetime          not null,
    metric_type text              not null,
    sub_type    text              not null,
    identifier  text              not null,
    value       integer default 0 not null
);

create index monitormetricraw_account_id_identifier_metric_type_sub_type_time
    on monitor_metric_raw (account_id, identifier, metric_type, sub_type, time);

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

create index monitorsystemconnnum_account_id_date
    on monitor_system_conn_num (account_id, date);

create index monitorsystemconnnum_created_at
    on monitor_system_conn_num (created_at desc);

create index monitorsystemconnnum_date
    on monitor_system_conn_num (date desc);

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

create index monitorsystemonterminal_account_id_date
    on monitor_system_on_terminal (account_id, date);

create index monitorsystemonterminal_created_at
    on monitor_system_on_terminal (created_at desc);

create index monitorsystemonterminal_date
    on monitor_system_on_terminal (date desc);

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

create index monitorsystemratestat_account_id_date
    on monitor_system_rate_stat (account_id, date);

create index monitorsystemratestat_created_at
    on monitor_system_rate_stat (created_at desc);

create index monitorsystemratestat_date
    on monitor_system_rate_stat (date desc);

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
    id              integer           not null
        primary key autoincrement,
    created_at      datetime          not null,
    updated_at      datetime          not null,
    client_ip       text              not null,
    count           integer default 0 not null,
    count_api_value integer default 0 not null,
    count_last_max  integer default 0 not null,
    count_last_time datetime,
    account_id      integer           not null
        constraint smart_dns_client_top_smart_dns_account_client_tops
            references smart_dns_account
            on delete cascade
);

create index smartdnsclienttop_account_id_client_ip
    on smart_dns_client_top (account_id, client_ip);

create index smartdnsclienttop_client_ip
    on smart_dns_client_top (client_ip desc);

create index smartdnsclienttop_created_at
    on smart_dns_client_top (created_at desc);

create table smart_dns_dns_query
(
    id                integer           not null
        primary key autoincrement,
    created_at        datetime          not null,
    updated_at        datetime          not null,
    date              date              not null,
    count             integer default 0 not null,
    count_daily_delta integer default 0 not null,
    account_id        integer           not null
        constraint smart_dns_dns_query_smart_dns_account_dns_queries
            references smart_dns_account
            on delete cascade
);

create index smartdnsdnsquery_account_id_date
    on smart_dns_dns_query (account_id, date);

create index smartdnsdnsquery_created_at
    on smart_dns_dns_query (created_at desc);

create index smartdnsdnsquery_date
    on smart_dns_dns_query (date desc);

create table smart_dns_domain_top
(
    id              integer           not null
        primary key autoincrement,
    created_at      datetime          not null,
    updated_at      datetime          not null,
    domain          text              not null,
    count           integer default 0 not null,
    count_api_value integer default 0 not null,
    count_last_max  integer default 0 not null,
    count_last_time datetime,
    account_id      integer           not null
        constraint smart_dns_domain_top_smart_dns_account_domain_tops
            references smart_dns_account
            on delete cascade
);

create index smartdnsdomaintop_account_id_domain
    on smart_dns_domain_top (account_id, domain);

create index smartdnsdomaintop_created_at
    on smart_dns_domain_top (created_at desc);

create index smartdnsdomaintop_domain
    on smart_dns_domain_top (domain desc);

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

