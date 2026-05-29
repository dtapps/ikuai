package database

import (
	"context"
	"fmt"
	"ikuai/internal/helper/bbolt"
	"ikuai/internal/helper/duckdb"
	"ikuai/internal/initialize"
	"log/slog"
	"time"
)

// ExampleUsage 使用示例
func ExampleUsage(ctx context.Context, logger *slog.Logger) {
	// ========== BoltDB 配置管理 ==========
	boltDB := initialize.InitBoltDB(ctx, logger)
	configMgr := bbolt.NewConfigManager(boltDB)

	// 初始化配置 bucket
	if err := configMgr.Init(); err != nil {
		logger.Error("初始化配置失败", slog.Any("err", err))
		return
	}

	// 保存配置
	if err := configMgr.Set("server_port", 8080); err != nil {
		logger.Error("保存配置失败", slog.Any("err", err))
	}

	if err := configMgr.Set("debug_mode", true); err != nil {
		logger.Error("保存配置失败", slog.Any("err", err))
	}

	// 读取配置
	port, err := configMgr.GetInt("server_port")
	if err != nil {
		logger.Error("读取配置失败", slog.Any("err", err))
	} else {
		logger.Info("服务器端口", slog.Int64("port", port))
	}

	debugMode, err := configMgr.GetBool("debug_mode")
	if err != nil {
		logger.Error("读取配置失败", slog.Any("err", err))
	} else {
		logger.Info("调试模式", slog.Bool("debug", debugMode))
	}

	// ========== DuckDB 分析数据 ==========
	duckDB := initialize.InitDuckDB(ctx, logger)
	analyticsMgr := duckdb.NewAnalyticsManager(duckDB)

	// 初始化分析表
	if err := analyticsMgr.Init(ctx); err != nil {
		logger.Error("初始化分析表失败", slog.Any("err", err))
		return
	}

	// 插入监控指标
	if err := analyticsMgr.InsertMetric(ctx, "cpu_usage", 1, 45.5, map[string]string{
		"host": "router1",
		"core": "0",
	}); err != nil {
		logger.Error("插入指标失败", slog.Any("err", err))
	}

	// 插入域名统计
	if err := analyticsMgr.InsertDomainStat(ctx, time.Now(), "example.com", 1000, 1); err != nil {
		logger.Error("插入域名统计失败", slog.Any("err", err))
	}

	// 插入小时统计
	if err := analyticsMgr.InsertHourlyStat(ctx, time.Now(), 5000, 500, 1); err != nil {
		logger.Error("插入小时统计失败", slog.Any("err", err))
	}

	// 查询 Top 域名
	topDomains, err := analyticsMgr.GetTopDomains(ctx, time.Now(), 10)
	if err != nil {
		logger.Error("查询 Top 域名失败", slog.Any("err", err))
	} else {
		for _, domain := range topDomains {
			logger.Info("Top 域名",
				slog.String("domain", domain.Domain),
				slog.Int64("count", domain.QueryCount),
			)
		}
	}

	fmt.Println("数据库使用示例完成")
}
