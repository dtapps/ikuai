package initialize

import (
	"context"
	"database/sql"
	"ikuai/internal/ent"
	_ "ikuai/internal/ent/runtime"
	"ikuai/internal/global"
	"ikuai/internal/helper/ent_slog"
	"log/slog"
	"sync"

	"entgo.io/ent/dialect"
	entSql "entgo.io/ent/dialect/sql"
	"modernc.org/sqlite"
)

func init() {
	sql.Register(dialect.SQLite, &sqlite.Driver{})
}

var entMutex sync.Once

// InitEntDb 初始化 业务数据库
func InitEntDb(ctx context.Context, logger *slog.Logger) {

	entMutex.Do(func() {

		logger.InfoContext(ctx, "Ent 服务正在启动")

		var err error

		// SQLite DSN，启用 WAL + 外键 + 超时
		dsn := "file:data/ent.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout=5000"

		// 1. 先打开原生 *sql.DB
		sqlDB, err := sql.Open("sqlite", dsn)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 业务数据库] 打开数据库失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		// 2. 设置连接池（防止并发写冲突）
		sqlDB.SetMaxOpenConns(1) // 串行写，防止 database is locked
		sqlDB.SetMaxIdleConns(1)

		// 3. 使用 entsql.OpenDB 包装为 ent 驱动
		driver := entSql.OpenDB(dialect.SQLite, sqlDB)

		// 3. 让 Ent 使用这个 DB  dialect.SQLite,
		opts := make([]ent.Option, 0, 4)
		opts = append(
			opts,
			ent.Driver(driver),
		)
		opts = append(
			opts,
			ent.Log(ent_slog.NewSlogLogger(logger, "ent").Log),
		)
		opts = append(
			opts,
			ent.Debug(),
		)
		global.GvaEntDb = ent.NewClient(opts...)

		// 4. 自动迁移
		if err := global.GvaEntDb.Schema.Create(ctx); err != nil {
			logger.ErrorContext(ctx, "[初始化 业务数据库] 自动迁移失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		logger.InfoContext(ctx, "Ent 服务启动成功")

	})
}

// CloseEntDb 关闭 业务数据库
func CloseEntDb(ctx context.Context, logger *slog.Logger) {
	if global.GvaEntDb != nil {
		if err := global.GvaEntDb.Close(); err != nil {
			logger.ErrorContext(ctx, "[关闭 业务数据库] 关闭错误",
				slog.Any("err", err),
			)
			panic(err)
		}
	}
}
