package core

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent_log"
	"log/slog"
	"sync"

	"go.dtapp.net/library/contrib/http_log"
)

var (
	coreDb     *ent.Client
	coreDbOnce sync.Once
)

// 注入数据库客户端
func InjectDb(db *ent.Client) {
	coreDbOnce.Do(func() {
		coreDb = db
	})
}

var (
	coreLogDb     *ent_log.Client
	coreLogDbOnce sync.Once
)

// 注入日志数据库客户端
func InjectLogDb(logDb *ent_log.Client) {
	coreLogDbOnce.Do(func() {
		coreLogDb = logDb
	})
}

var (
	coreLogger     *slog.Logger
	coreLoggerOnce sync.Once
)

// 注入日志客户端
func InjectLogger(logger *slog.Logger) {
	coreLoggerOnce.Do(func() {
		coreLogger = logger
	})
}

var (
	coreHttpTransport     *http_log.LoggingRoundTripper
	coreHttpTransportOnce sync.Once
)

// 注入HTTP传输客户端
func InjectHttpTransport(httpTransport *http_log.LoggingRoundTripper) {
	coreHttpTransportOnce.Do(func() {
		coreHttpTransport = httpTransport
	})
}
