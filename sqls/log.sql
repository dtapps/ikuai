create table http_log
(
    id               integer  not null
        primary key autoincrement,
    hostname         text,
    method           text,
    url              text,
    request_headers  json,
    request_body     json,
    status_code      integer,
    response_headers json,
    response_body    json,
    elapse_time      integer,
    is_error         bool default false,
    created_at       datetime not null,
    go_version       text,
    plugin_version   text
);

create index httplog_created_at
    on http_log (created_at desc);

create index httplog_hostname
    on http_log (hostname);

create index httplog_method
    on http_log (method);

create index httplog_status_code
    on http_log (status_code);

create index httplog_url
    on http_log (url);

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

