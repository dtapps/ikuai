package schema

import (
	"ikuai/internal/ent/schema/schemamixin"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// MonitorDailyMetrics holds the schema definition for the MonitorDailyMetrics entity.
type MonitorDailyMetrics struct {
	ent.Schema
}

// Annotations of the MonitorDailyMetrics.
func (MonitorDailyMetrics) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_daily_metrics"},
		schema.Comment("日指标监控"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorDailyMetrics.
func (MonitorDailyMetrics) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the MonitorDailyMetrics.
func (MonitorDailyMetrics) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			StorageKey("id"). // 用 id 覆盖 框架的 id
			Positive().       // 正数
			Immutable().
			Comment("序号").
			Annotations(entsql.WithComments(true)),

		field.Time("date").
			Default(time.Now).
			Immutable().
			Comment("统计日期").
			SchemaType(map[string]string{
				dialect.MySQL:    "date",
				dialect.Postgres: "date",
				dialect.SQLite:   "date",
			}).
			Annotations(entsql.WithComments(true)),

		field.Enum("metric_type").
			Values(
				"adguardhome_client_top",
				"adguardhome_dns_query",
				"adguardhome_domain_top",
				"smart_dns_client_top",
				"smart_dns_dns_query",
				"smart_dns_domain_top",
			).
			Immutable().
			Comment("业务逻辑表名").
			Annotations(entsql.WithComments(true)),

		field.Enum("sub_type").
			Values(
				"count",
				"query_count",
			).
			Immutable().
			Comment("具体的列名").
			Annotations(entsql.WithComments(true)),

		field.String("identifier").
			NotEmpty().
			Immutable().
			Comment("该表的主键/唯一标识值").
			Annotations(entsql.WithComments(true)),

		field.Int64("incremental_value").
			Default(0).
			Comment("增量值").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the MonitorDailyMetrics.
func (MonitorDailyMetrics) Edges() []ent.Edge {
	return nil
}

// Indexes of the MonitorDailyMetrics.
func (MonitorDailyMetrics) Indexes() []ent.Index {
	return []ent.Index{
		// 唯一索引
		index.Fields("date", "metric_type", "sub_type", "identifier").
			Unique().
			Annotations(entsql.WithComments(true)),

		// 按统计日期+统计维度类型+唯一标识排序
		index.Fields("date", "metric_type", "sub_type").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
