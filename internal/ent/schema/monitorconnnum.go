package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorConnNum holds the schema definition for the MonitorConnNum entity.
type MonitorConnNum struct {
	ent.Schema
}

// Annotations of the MonitorConnNum.
func (MonitorConnNum) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_conn_num"},
		schema.Comment("监控中心 负载监控 网络连接数"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorConnNum.
func (MonitorConnNum) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.SyncAtMixin{},
	}
}

// Fields of the MonitorConnNum.
func (MonitorConnNum) Fields() []ent.Field {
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

		field.Int64("conn_num").
			Optional().
			Comment("连接数"),
	}
}

// Edges of the MonitorConnNum.
func (MonitorConnNum) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorConnNum
		edge.From("account", Account.Type).
			Ref("monitor_conn_nums").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}
