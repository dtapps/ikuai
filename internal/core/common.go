package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitordailymetrics"
	"time"

	"entgo.io/ent/dialect/sql"
)

// UpsertDailyMetric 通用增量指标写入函数
// mType: 业务表名枚举, sType: 字段名枚举, identifier: 唯一标识(IP/域名), delta: 算出的增量
func UpsertDailyMetric(ctx context.Context, mType monitordailymetrics.MetricType, sType monitordailymetrics.SubType, identifier string, delta int64) error {
	if delta <= 0 {
		return nil
	}

	// 1. 处理日期：强制截断时分秒，确保 SQLite/MySQL 的 Date 类型匹配
	now := time.Now().Local()
	pureDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 2. 执行原子累加
	return coreDb.MonitorDailyMetrics.Create().
		SetDate(pureDate).
		SetMetricType(mType).
		SetSubType(sType).
		SetIdentifier(identifier).
		SetIncrementalValue(delta).
		OnConflict(
			sql.ConflictColumns(
				monitordailymetrics.FieldDate,
				monitordailymetrics.FieldMetricType,
				monitordailymetrics.FieldSubType,
				monitordailymetrics.FieldIdentifier,
			),
		).
		Update(func(u *ent.MonitorDailyMetricsUpsert) {
			// 核心：在数据库层面执行 incremental_value = incremental_value + delta
			u.AddIncrementalValue(delta)
		}).
		Exec(ctx)
}
