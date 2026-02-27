package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// InterfaceTrafficStat holds the schema definition for the InterfaceTrafficStat entity.
type InterfaceTrafficStat struct {
	ent.Schema
}

// Annotations of the InterfaceTrafficStat.
func (InterfaceTrafficStat) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "interface_traffic_stat"},
		schema.Comment("线路监控 线路监控"),
		entsql.WithComments(true),
	}
}

// Mixin of the InterfaceTrafficStat.
func (InterfaceTrafficStat) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the InterfaceTrafficStat.
func (InterfaceTrafficStat) Fields() []ent.Field {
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

		field.Int64("total_down").
			Optional().
			Comment("累计下行"),
	}
}

// Edges of the InterfaceTrafficStat.
func (InterfaceTrafficStat) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> InterfaceTrafficStat
		edge.From("account", Account.Type).
			Ref("interface_traffic_stats").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}
