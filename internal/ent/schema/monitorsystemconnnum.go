package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorSystemConnNum holds the schema definition for the MonitorSystemConnNum entity.
type MonitorSystemConnNum struct {
	ent.Schema
}

// Annotations of the MonitorSystemConnNum.
func (MonitorSystemConnNum) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_system_conn_num"},
		schema.Comment("监控中心 负载监控 网络连接数"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorSystemConnNum.
func (MonitorSystemConnNum) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the MonitorSystemConnNum.
func (MonitorSystemConnNum) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			StorageKey("id"). // 用 id 覆盖 框架的 id
			Positive().       // 正数
			Immutable().
			Comment("序号").
			Annotations(entsql.WithComments(true)),

		field.Uint64("account_id").
			Positive(). // 正数
			Immutable().
			Comment("账号序号").
			Annotations(entsql.WithComments(true)),

		field.Time("sync_at").
			Optional().
			Deprecated("已被 date 替代").
			Comment("最近一次同步时间").
			Annotations(entsql.WithComments(true)),

		field.Time("date").
			Optional().
			SchemaType(map[string]string{
				dialect.MySQL:    "date",
				dialect.Postgres: "date",
				dialect.SQLite:   "date",
			}).
			Comment("日期").
			Annotations(entsql.WithComments(true)),

		field.Int64("conn_num").
			Optional().
			Comment("连接数"),

		field.Int64("conn_num_daily_delta").
			Default(0).
			Comment("连接数（日增长量；相比前一天的 conn_num 变化，可为负）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the MonitorSystemConnNum.
func (MonitorSystemConnNum) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorSystemConnNum
		edge.From("account", Account.Type).
			Ref("monitor_system_conn_nums").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the MonitorSystemConnNum.
func (MonitorSystemConnNum) Indexes() []ent.Index {
	return []ent.Index{}
}
