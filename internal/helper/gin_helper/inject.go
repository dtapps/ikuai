package gin_helper

import (
	"log/slog"
	"sync"
)

var (
	helperLogger     *slog.Logger
	helperLoggerOnce sync.Once
)

// 注入日志客户端
func InjectLogger(logger *slog.Logger) {
	helperLoggerOnce.Do(func() {
		helperLogger = logger
	})
}
