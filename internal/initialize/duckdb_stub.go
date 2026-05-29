//go:build !duckdb

package initialize

import (
	"context"
	"database/sql"
	"log/slog"
)

// InitDuckDB 初始化 DuckDB 数据库（Stub 版本）
// 当没有 duckdb build tag 时，返回 nil
// 需要在 Linux + CGO 环境下使用，添加 tag: -tags duckdb
func InitDuckDB(ctx context.Context, logger *slog.Logger) *sql.DB {
	logger.WarnContext(ctx, "DuckDB 未启用，使用 stub 实现。如需启用，请添加 build tag: -tags duckdb")
	return nil
}

// GetDuckDB 获取 DuckDB 实例（Stub 版本）
func GetDuckDB() *sql.DB {
	return nil
}

// CloseDuckDB 关闭 DuckDB 数据库（Stub 版本）
func CloseDuckDB(ctx context.Context, logger *slog.Logger) {
	// 无需操作
}
