//go:build duckdb

package initialize

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/duckdb/duckdb-go/v2"
)

var (
	duckdbDB   *sql.DB
	duckdbOnce sync.Once
)

// InitDuckDB 初始化 DuckDB 数据库
// DuckDB 用于数据分析、报表生成等 OLAP 场景
// 注意：DuckDB 依赖 CGO，某些架构可能不支持
func InitDuckDB(ctx context.Context, logger *slog.Logger) *sql.DB {
	duckdbOnce.Do(func() {
		logger.InfoContext(ctx, "DuckDB 服务正在启动")

		// 确保数据目录存在
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0750); err != nil {
			logger.ErrorContext(ctx, "[初始化 DuckDB] 创建数据目录失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		dbPath := filepath.Join(dataDir, "duckdb.db")

		// 打开数据库
		db, err := sql.Open("duckdb", dbPath)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 DuckDB] 打开数据库失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		// 测试连接
		if err := db.PingContext(ctx); err != nil {
			logger.ErrorContext(ctx, "[初始化 DuckDB] 连接测试失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		duckdbDB = db
		logger.InfoContext(ctx, "DuckDB 服务启动成功", slog.String("path", dbPath))
	})

	return duckdbDB
}

// GetDuckDB 获取 DuckDB 实例
func GetDuckDB() *sql.DB {
	if duckdbDB == nil {
		panic("DuckDB 未初始化，请先调用 InitDuckDB")
	}
	return duckdbDB
}

// CloseDuckDB 关闭 DuckDB 数据库
func CloseDuckDB(ctx context.Context, logger *slog.Logger) {
	if duckdbDB != nil {
		if err := duckdbDB.Close(); err != nil {
			logger.ErrorContext(ctx, "[关闭 DuckDB] 关闭数据库失败",
				slog.Any("err", err),
			)
		} else {
			logger.InfoContext(ctx, "DuckDB 服务已关闭")
		}
	}
}
