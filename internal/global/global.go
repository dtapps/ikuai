package global

import (
	"database/sql"
	"ikuai/internal/ent"
	"ikuai/internal/ent_log"
	"ikuai/internal/sqlc"
	"ikuai/internal/sqlc_log"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"
	"go.dtapp.net/library/contrib/http_log"
)

// 打包时注入
var (
	Version   = "dev"     // 版本号
	GitCommit = "unknown" // Git 提交 ID
	BuildTime = "unknown" // 构建时间
)

var (
	StartTime time.Time // 启动时间
)

var (
	DefaultTimezone string = "Asia/Shanghai" // 默认时区
)

// GvaConfig 变量
var (
	GvaSlog        *slog.Logger // slog 日志
	GvaEntSlog     *slog.Logger // ent 业务数据库日志
	GvaEntLogSlog  *slog.Logger // ent 日志数据库日志
	GvaSqlcSlog    *slog.Logger // sqlc 业务数据库日志
	GvaSqlcLogSlog *slog.Logger // sqlc 日志数据库日志
	GvaGinSlog     *slog.Logger // gin 日志
	GvaGocronSlog  *slog.Logger // gocron 日志
	GvaHttpSlog    *slog.Logger // http 日志

	GvaEntDb        *ent.Client     // 业务数据库
	GvaEntSqlDB     *sql.DB         // 业务数据库底层连接（供 sqlc 复用）
	GvaSqlcStore    *sqlc.Store     // sqlc 业务数据存储
	GvaEntLogDb     *ent_log.Client // 日志数据库
	GvaEntLogSqlDB  *sql.DB         // 日志数据库底层连接（供 sqlc 复用）
	GvaSqlcLogStore *sqlc_log.Store // sqlc 日志数据存储

	GvaGoCron        gocron.Scheduler // 定时任务
	GvaGoCronRunning int32            // 定时任务状态 0=停 1=运行

	GvaHttpLog *http_log.LoggingRoundTripper // HTTP框架日志
)

func init() {
	StartTime = time.Now().UTC()
}
