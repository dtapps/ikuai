package core

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent_log"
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
	coreHttpTransport     *http_log.LoggingRoundTripper
	coreHttpTransportOnce sync.Once
)

// 注入HTTP传输客户端
func InjectHttpTransport(httpTransport *http_log.LoggingRoundTripper) {
	coreHttpTransportOnce.Do(func() {
		coreHttpTransport = httpTransport
	})
}
