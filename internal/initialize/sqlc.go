package initialize

import (
	"context"
	"ikuai/internal/global"
	"ikuai/internal/helper/sys_env"
	"ikuai/internal/sqlc_log"
	"log/slog"
	"sync"
)

var sqlcLogMutex sync.Once

// InitSqlcLog 初始化 sqlc 日志存储
// 复用 ent log 的数据库连接，避免重复打开数据库文件
func InitSqlcLog(ctx context.Context, logger *slog.Logger) {

	sqlcLogMutex.Do(func() {

		if !sys_env.GvaEnv.LOG_DB_ENABLE && global.GvaEntLogSqlDB == nil {
			return
		}

		logger.InfoContext(ctx, "SqlcLog 服务正在启动")

		// 创建 sqlc store
		store, err := sqlc_log.NewStore(global.GvaEntLogSqlDB)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 sqlc 日志数据库] 创建 store 失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		// 注入到全局变量
		global.GvaSqlcLogStore = store

		logger.InfoContext(ctx, "SqlcLog 服务启动成功")
	})
}

// CloseSqlcLog 关闭 sqlc 日志数据库
func CloseSqlcLog(ctx context.Context, logger *slog.Logger) {
	if global.GvaSqlcLogStore != nil {
		if err := global.GvaSqlcLogStore.Close(); err != nil {
			logger.ErrorContext(ctx, "[关闭 sqlc 日志数据库] 关闭错误",
				slog.Any("err", err),
			)
			panic(err)
		}
	}
}
