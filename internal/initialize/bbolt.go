package initialize

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	bolt "go.etcd.io/bbolt"
)

var (
	bboltDB   *bolt.DB
	bboltOnce sync.Once
)

// InitBoltDB 初始化 BoltDB 数据库
// BoltDB 用于存储配置、缓存等简单的键值对数据
// 纯 Go 实现，支持所有架构（包括 MIPS）
func InitBoltDB(ctx context.Context, logger *slog.Logger) *bolt.DB {
	bboltOnce.Do(func() {
		logger.InfoContext(ctx, "BoltDB 服务正在启动")

		// 确保数据目录存在
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0750); err != nil { //nolint:gosec // 数据目录需要组访问权限
			logger.ErrorContext(ctx, "[初始化 BoltDB] 创建数据目录失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		dbPath := filepath.Join(dataDir, "bbolt.db")

		// 打开数据库
		db, err := bolt.Open(dbPath, 0600, nil)
		if err != nil {
			logger.ErrorContext(ctx, "[初始化 BoltDB] 打开数据库失败",
				slog.Any("err", err),
			)
			panic(err)
		}

		bboltDB = db
		logger.InfoContext(ctx, "BoltDB 服务启动成功", slog.String("path", dbPath))
	})

	return bboltDB
}

// GetBoltDB 获取 BoltDB 实例
func GetBoltDB() *bolt.DB {
	if bboltDB == nil {
		panic("BoltDB 未初始化，请先调用 InitBoltDB")
	}
	return bboltDB
}

// CloseBoltDB 关闭 BoltDB 数据库
func CloseBoltDB(ctx context.Context, logger *slog.Logger) {
	if bboltDB != nil {
		if err := bboltDB.Close(); err != nil {
			logger.ErrorContext(ctx, "[关闭 BoltDB] 关闭数据库失败",
				slog.Any("err", err),
			)
		} else {
			logger.InfoContext(ctx, "BoltDB 服务已关闭")
		}
	}
}
