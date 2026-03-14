package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// SmartDnsClientTop holds the schema definition for the SmartDnsClientTop entity.
type SmartDnsClientTop struct {
	ent.Schema
}

// Annotations of the SmartDnsClientTop.
func (SmartDnsClientTop) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "smart_dns_client_top"},
		schema.Comment("SmartDNS 客户端Top"),
		entsql.WithComments(true),
	}
}

// Mixin of the SmartDnsClientTop.
func (SmartDnsClientTop) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the SmartDnsClientTop.
func (SmartDnsClientTop) Fields() []ent.Field {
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

		field.String("client_ip").
			NotEmpty().
			Comment("客户端IP").
			Annotations(entsql.WithComments(true)),

		field.Int64("query_count").
			Optional().
			Default(0).
			Comment("查询次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_query_count").
			Optional().
			Default(0).
			Deprecated("已被 query_count_api_value 替代").
			Comment("最新查询次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("query_count_api_value").
			Optional().
			Default(0).
			Comment("查询次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Time("timestamp_start").
			Optional().
			Comment("开始时间").
			Annotations(entsql.WithComments(true)),

		field.Time("timestamp_end").
			Optional().
			Comment("结束时间").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the SmartDnsClientTop.
func (SmartDnsClientTop) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 SmartDnsAccount -> SmartDnsClientTop
		edge.From("account", SmartDnsAccount.Type).
			Ref("client_tops").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the SmartDnsClientTop.
func (SmartDnsClientTop) Indexes() []ent.Index {
	return []ent.Index{}
}
