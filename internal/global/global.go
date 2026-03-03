package global

import (
	"ikuai/internal/ent"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"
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
	GvaSlog       *slog.Logger // slog 日志
	GvaEntSlog    *slog.Logger // ent 日志
	GvaGinSlog    *slog.Logger // gin 日志
	GvaGocronSlog *slog.Logger // gocron 日志

	GvaEntDb *ent.Client // 业务数据库

	GvaGoCron        gocron.Scheduler // 定时任务
	GvaGoCronRunning int32            // 定时任务状态 0=停 1=运行

)

func init() {
	StartTime = time.Now().UTC()
}
