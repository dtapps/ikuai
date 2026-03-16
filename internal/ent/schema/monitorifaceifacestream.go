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
			Comment("线路").
			Annotations(entsql.WithComments(true)),

		field.String("ip_addr").
			Optional().
			Comment("IP地址").
			Annotations(entsql.WithComments(true)),

		field.Int("connect_num").
			Default(0).
			Comment("连接数").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up").
			Default(0).
			Comment("累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_up").
			Default(0).
			Deprecated("已被 total_up_api_value 替代").
			Comment("最新累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up_api_value").
			Default(0).
			Comment("累计上行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down").
			Default(0).
			Comment("累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_down").
			Default(0).
			Deprecated("已被 total_down_api_value 替代").
			Comment("最新累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down_api_value").
			Default(0).
			Comment("累计下行（API返回值）").
			Annotations(entsql.WithComments(true)),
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
