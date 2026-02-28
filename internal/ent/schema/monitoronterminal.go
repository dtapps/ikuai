package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorOnTerminal holds the schema definition for the MonitorOnTerminal entity.
type MonitorOnTerminal struct {
	ent.Schema
}

// Annotations of the MonitorOnTerminal.
func (MonitorOnTerminal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_on_terminal"},
		schema.Comment("监控中心 负载监控 在线终端"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorOnTerminal.
func (MonitorOnTerminal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.SyncAtMixin{},
	}
}

// Fields of the MonitorOnTerminal.
func (MonitorOnTerminal) Fields() []ent.Field {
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

		field.Int64("on_terminal").
			Optional().
			Comment("在线终端数"),
	}
}

// Edges of the MonitorOnTerminal.
func (MonitorOnTerminal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorOnTerminal
		edge.From("account", Account.Type).
			Ref("monitor_on_terminals").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}
