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

// AdGuardHomeDomainTop holds the schema definition for the AdGuardHomeDomainTop entity.
type AdGuardHomeDomainTop struct {
	ent.Schema
}

// Annotations of the AdGuardHomeDomainTop.
func (AdGuardHomeDomainTop) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "adguardhome_domain_top"},
		schema.Comment("AdGuardHome 域名Top"),
		entsql.WithComments(true),
	}
}

// Mixin of the AdGuardHomeDomainTop.
func (AdGuardHomeDomainTop) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the AdGuardHomeDomainTop.
func (AdGuardHomeDomainTop) Fields() []ent.Field {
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

		field.String("domain").
			NotEmpty().
			Immutable().
			Comment("域名").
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

// Edges of the AdGuardHomeDomainTop.
func (AdGuardHomeDomainTop) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 AdGuardHomeAccount -> AdGuardHomeDomainTop
		edge.From("account", AdGuardHomeAccount.Type).
			Ref("domain_tops").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the AdGuardHomeDomainTop.
func (AdGuardHomeDomainTop) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按域名排序
		index.Fields("domain").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+域名排序
		index.Fields("account_id", "domain").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
