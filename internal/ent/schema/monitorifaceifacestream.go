package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorIfaceIfaceStream holds the schema definition for the MonitorIfaceIfaceStream entity.
type MonitorIfaceIfaceStream struct {
	ent.Schema
}

// Annotations of the MonitorIfaceIfaceStream.
func (MonitorIfaceIfaceStream) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_iface_iface_stream"},
		schema.Comment("监控中心 线路监控 线路监控"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorIfaceIfaceStream.
func (MonitorIfaceIfaceStream) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the MonitorIfaceIfaceStream.
func (MonitorIfaceIfaceStream) Fields() []ent.Field {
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

		field.String("interface").
			NotEmpty().
			Comment("线路"),

		field.String("ip_addr").
			Optional().
			Comment("IP地址"),

		field.Int("connect_num").
			Optional().
			Comment("连接数"),

		field.Int64("total_up").
			Optional().
			Comment("累计上行"),

		field.Int64("last_raw_up").
			Default(0).
			Comment("最新累计上行"),

		field.Int64("total_down").
			Optional().
			Comment("累计下行"),

		field.Int64("last_raw_down").
			Default(0).
			Comment("最新累计下行"),
	}
}

// Edges of the MonitorIfaceIfaceStream.
func (MonitorIfaceIfaceStream) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorIfaceIfaceStream
		edge.From("account", Account.Type).
			Ref("monitor_iface_iface_streams").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the MonitorIfaceIfaceStream.
func (MonitorIfaceIfaceStream) Indexes() []ent.Index {
	return []ent.Index{}
}
