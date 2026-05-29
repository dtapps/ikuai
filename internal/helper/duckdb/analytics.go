//go:build duckdb

package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// AnalyticsManager DuckDB 分析数据管理器
type AnalyticsManager struct {
	db *sql.DB
}

// NewAnalyticsManager 创建分析数据管理器
func NewAnalyticsManager(db *sql.DB) *AnalyticsManager {
	return &AnalyticsManager{db: db}
}

// Init 初始化分析表
func (a *AnalyticsManager) Init(ctx context.Context) error {
	// 创建监控指标表
	queries := []string{
		`CREATE TABLE IF NOT EXISTS metrics (
			id INTEGER PRIMARY KEY,
			timestamp TIMESTAMP NOT NULL,
			metric_type VARCHAR(50) NOT NULL,
			account_id BIGINT,
			value DOUBLE NOT NULL,
			labels MAP(VARCHAR, VARCHAR)
		)`,
		`CREATE TABLE IF NOT EXISTS domain_stats (
			id INTEGER PRIMARY KEY,
			date DATE NOT NULL,
			domain VARCHAR(255) NOT NULL,
			query_count BIGINT NOT NULL,
			account_id BIGINT
		)`,
		`CREATE TABLE IF NOT EXISTS hourly_stats (
			id INTEGER PRIMARY KEY,
			hour TIMESTAMP NOT NULL,
			total_queries BIGINT NOT NULL,
			blocked_queries BIGINT NOT NULL,
			account_id BIGINT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_time ON metrics(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_type ON metrics(metric_type)`,
		`CREATE INDEX IF NOT EXISTS idx_domain_stats_date ON domain_stats(date)`,
		`CREATE INDEX IF NOT EXISTS idx_hourly_stats_hour ON hourly_stats(hour)`,
	}

	for _, query := range queries {
		if _, err := a.db.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("init table failed: %w", err)
		}
	}

	return nil
}

// InsertMetric 插入监控指标
func (a *AnalyticsManager) InsertMetric(ctx context.Context, metricType string, accountID int64, value float64, labels map[string]string) error {
	query := `INSERT INTO metrics (timestamp, metric_type, account_id, value, labels) 
			  VALUES (?, ?, ?, ?, ?)`

	_, err := a.db.ExecContext(ctx, query, time.Now(), metricType, accountID, value, labels)
	return err
}

// InsertDomainStat 插入域名统计
func (a *AnalyticsManager) InsertDomainStat(ctx context.Context, date time.Time, domain string, queryCount int64, accountID int64) error {
	query := `INSERT INTO domain_stats (date, domain, query_count, account_id) 
			  VALUES (?, ?, ?, ?)`

	_, err := a.db.ExecContext(ctx, query, date, domain, queryCount, accountID)
	return err
}

// InsertHourlyStat 插入小时统计
func (a *AnalyticsManager) InsertHourlyStat(ctx context.Context, hour time.Time, totalQueries, blockedQueries int64, accountID int64) error {
	query := `INSERT INTO hourly_stats (hour, total_queries, blocked_queries, account_id) 
			  VALUES (?, ?, ?, ?)`

	_, err := a.db.ExecContext(ctx, query, hour, totalQueries, blockedQueries, accountID)
	return err
}

// GetMetricsByTimeRange 按时间范围查询指标
func (a *AnalyticsManager) GetMetricsByTimeRange(ctx context.Context, metricType string, start, end time.Time) ([]MetricRow, error) {
	query := `SELECT timestamp, metric_type, account_id, value, labels 
			  FROM metrics 
			  WHERE metric_type = ? AND timestamp BETWEEN ? AND ?
			  ORDER BY timestamp`

	rows, err := a.db.QueryContext(ctx, query, metricType, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MetricRow
	for rows.Next() {
		var row MetricRow
		if err := rows.Scan(&row.Timestamp, &row.MetricType, &row.AccountID, &row.Value, &row.Labels); err != nil {
			return nil, err
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

// GetTopDomains 获取查询量最高的域名
func (a *AnalyticsManager) GetTopDomains(ctx context.Context, date time.Time, limit int) ([]DomainStatRow, error) {
	query := `SELECT domain, SUM(query_count) as total_count
			  FROM domain_stats 
			  WHERE date = ?
			  GROUP BY domain
			  ORDER BY total_count DESC
			  LIMIT ?`

	rows, err := a.db.QueryContext(ctx, query, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DomainStatRow
	for rows.Next() {
		var row DomainStatRow
		if err := rows.Scan(&row.Domain, &row.QueryCount); err != nil {
			return nil, err
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

// GetHourlyStatsSummary 获取小时统计摘要
func (a *AnalyticsManager) GetHourlyStatsSummary(ctx context.Context, start, end time.Time) ([]HourlySummaryRow, error) {
	query := `SELECT 
				DATE_TRUNC('hour', hour) as hour_slot,
				SUM(total_queries) as total,
				SUM(blocked_queries) as blocked
			  FROM hourly_stats 
			  WHERE hour BETWEEN ? AND ?
			  GROUP BY hour_slot
			  ORDER BY hour_slot`

	rows, err := a.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []HourlySummaryRow
	for rows.Next() {
		var row HourlySummaryRow
		if err := rows.Scan(&row.Hour, &row.TotalQueries, &row.BlockedQueries); err != nil {
			return nil, err
		}
		results = append(results, row)
	}

	return results, rows.Err()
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
