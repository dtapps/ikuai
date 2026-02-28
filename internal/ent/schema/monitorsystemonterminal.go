package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorSystemOnTerminal holds the schema definition for the MonitorSystemOnTerminal entity.
type MonitorSystemOnTerminal struct {
	ent.Schema
}

// Annotations of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_system_on_terminal"},
		schema.Comment("监控中心 负载监控 在线终端"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.SyncAtMixin{},
	}
}

// Fields of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Fields() []ent.Field {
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

// Edges of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorSystemOnTerminal
		edge.From("account", Account.Type).
			Ref("monitor_system_on_terminals").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}
