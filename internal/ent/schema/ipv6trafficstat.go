package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Ipv6TrafficStat holds the schema definition for the Ipv6TrafficStat entity.
type Ipv6TrafficStat struct {
	ent.Schema
}

// Annotations of the Ipv6TrafficStat.
func (Ipv6TrafficStat) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ipv6_traffic_stat"},
		schema.Comment("线路监控 IPv6线路详情"),
		entsql.WithComments(true),
	}
}

// Mixin of the Ipv6TrafficStat.
func (Ipv6TrafficStat) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the Ipv6TrafficStat.
func (Ipv6TrafficStat) Fields() []ent.Field {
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

		field.Int("conn").
			Optional().
			Comment("连接数"),

		field.Int64("total_upload").
			Optional().
			Comment("累计上行"),

		field.Int64("total_download").
			Optional().
			Comment("累计下行"),
	}
}

// Edges of the Ipv6TrafficStat.
func (Ipv6TrafficStat) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> Ipv6TrafficStat
		edge.From("account", Account.Type).
			Ref("ipv6_traffic_stats").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}
