//go:build !duckdb

package duckdb

import (
	"context"
	"database/sql"
	"time"
)

// AnalyticsManager DuckDB 分析数据管理器（Stub 版本）
type AnalyticsManager struct{}

// NewAnalyticsManager 创建分析数据管理器（Stub 版本）
func NewAnalyticsManager(db *sql.DB) *AnalyticsManager {
	return &AnalyticsManager{}
}

// Init 初始化分析表（Stub 版本）
func (a *AnalyticsManager) Init(ctx context.Context) error {
	return nil
}

// InsertMetric 插入监控指标（Stub 版本）
func (a *AnalyticsManager) InsertMetric(ctx context.Context, metricType string, accountID int64, value float64, labels map[string]string) error {
	return nil
}

// InsertDomainStat 插入域名统计（Stub 版本）
func (a *AnalyticsManager) InsertDomainStat(ctx context.Context, date time.Time, domain string, queryCount int64, accountID int64) error {
	return nil
}

// InsertHourlyStat 插入小时统计（Stub 版本）
func (a *AnalyticsManager) InsertHourlyStat(ctx context.Context, hour time.Time, totalQueries, blockedQueries int64, accountID int64) error {
	return nil
}

// GetMetricsByTimeRange 按时间范围查询指标（Stub 版本）
func (a *AnalyticsManager) GetMetricsByTimeRange(ctx context.Context, metricType string, start, end time.Time) ([]MetricRow, error) {
	return nil, nil
}

// GetTopDomains 获取查询量最高的域名（Stub 版本）
func (a *AnalyticsManager) GetTopDomains(ctx context.Context, date time.Time, limit int) ([]DomainStatRow, error) {
	return nil, nil
}

// GetHourlyStatsSummary 获取小时统计摘要（Stub 版本）
func (a *AnalyticsManager) GetHourlyStatsSummary(ctx context.Context, start, end time.Time) ([]HourlySummaryRow, error) {
	return nil, nil
}

// MetricRow 指标行
type MetricRow struct {
	Timestamp  time.Time
	MetricType string
	AccountID  int64
	Value      float64
	Labels     map[string]string
}

// DomainStatRow 域名统计行
type DomainStatRow struct {
	Domain     string
	QueryCount int64
}

// HourlySummaryRow 小时摘要行
type HourlySummaryRow struct {
	Hour           time.Time
	TotalQueries   int64
	BlockedQueries int64
}
