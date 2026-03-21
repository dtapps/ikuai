package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AdGuardHomeClientTop holds the schema definition for the AdGuardHomeClientTop entity.
type AdGuardHomeClientTop struct {
	ent.Schema
}

// Annotations of the AdGuardHomeClientTop.
func (AdGuardHomeClientTop) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "adguardhome_client_top"},
		schema.Comment("AdGuardHome 客户端Top"),
		entsql.WithComments(true),
	}
}

// Mixin of the AdGuardHomeClientTop.
func (AdGuardHomeClientTop) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the AdGuardHomeClientTop.
func (AdGuardHomeClientTop) Fields() []ent.Field {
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
			Immutable().
			Comment("客户端IP").
			Annotations(entsql.WithComments(true)),

		field.Int64("count").
			Default(0).
			Comment("次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("count_api_value").
			Default(0).
			Comment("次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("count_last_max").
			Default(0).
			Comment("次数（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("count_last_time").
			Optional().
			Comment("次数（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the AdGuardHomeClientTop.
func (AdGuardHomeClientTop) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 AdGuardHomeAccount -> AdGuardHomeClientTop
		edge.From("account", AdGuardHomeAccount.Type).
			Ref("client_tops").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the AdGuardHomeClientTop.
func (AdGuardHomeClientTop) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按客户端IP排序
		index.Fields("client_ip").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+客户端IP排序
		index.Fields("account_id", "client_ip").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
