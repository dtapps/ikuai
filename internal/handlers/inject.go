package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent_log"
	"log/slog"
	"sync"

	"go.dtapp.net/library/contrib/http_log"
)

var (
	handlerDb     *ent.Client
	handlerDbOnce sync.Once
)

// 注入数据库客户端
func InjectDb(db *ent.Client) {
	handlerDbOnce.Do(func() {
		handlerDb = db
	})
}

var (
	handlerLogDb     *ent_log.Client
	handlerLogDbOnce sync.Once
)

// 注入日志数据库客户端
func InjectLogDb(logDb *ent_log.Client) {
	handlerLogDbOnce.Do(func() {
		handlerLogDb = logDb
	})
}

var (
	handlerLogger     *slog.Logger
	handlerLoggerOnce sync.Once
)

// 注入日志客户端
func InjectLogger(logger *slog.Logger) {
	handlerLoggerOnce.Do(func() {
		handlerLogger = logger
	})
}

var (
	handlerHttpTransport     *http_log.LoggingRoundTripper
	handlerHttpTransportOnce sync.Once
)

// 注入HTTP传输客户端
func InjectHttpTransport(httpTransport *http_log.LoggingRoundTripper) {
	handlerHttpTransportOnce.Do(func() {
		handlerHttpTransport = httpTransport
	})
}
