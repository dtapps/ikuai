package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent_log"
	"log/slog"
	"sync"

	"go.dtapp.net/library/contrib/http_log"
)

var (
	db     *ent.Client
	dbOnce sync.Once
)

// 注入数据库客户端
func InjectDb(db *ent.Client) {
	dbOnce.Do(func() {
		db = db
	})
}

var (
	logDb     *ent_log.Client
	logDbOnce sync.Once
)

// 注入日志数据库客户端
func InjectLogDb(logDb *ent_log.Client) {
	logDbOnce.Do(func() {
		logDb = logDb
	})
}

var (
	logger     *slog.Logger
	loggerOnce sync.Once
)

// 注入日志客户端
func InjectLogger(logger *slog.Logger) {
	loggerOnce.Do(func() {
		logger = logger
	})
}

var (
	httpTransport     *http_log.LoggingRoundTripper
	httpTransportOnce sync.Once
)

// 注入HTTP传输客户端
func InjectHttpTransport(httpTransport *http_log.LoggingRoundTripper) {
	httpTransportOnce.Do(func() {
		httpTransport = httpTransport
	})
}
