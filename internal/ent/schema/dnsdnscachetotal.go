package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// DnsDnsCacheTotal holds the schema definition for the DnsDnsCacheTotal entity.
type DnsDnsCacheTotal struct {
	ent.Schema
}

// Annotations of the DnsDnsCacheTotal.
func (DnsDnsCacheTotal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "dns_dns_cache_total"},
		schema.Comment("网络配置 DNS服务 累计请求次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the DnsDnsCacheTotal.
func (DnsDnsCacheTotal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the DnsDnsCacheTotal.
func (DnsDnsCacheTotal) Fields() []ent.Field {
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

		field.Int64("hit").
			Default(0).
			Comment("命中缓存").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_hit").
			Default(0).
			Deprecated("已被 hit_api_value 替代").
			Comment("最新命中缓存").
			Annotations(entsql.WithComments(true)),

		field.Int64("hit_api_value").
			Default(0).
			Comment("命中缓存（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("miss").
			Default(0).
			Comment("未命中缓存").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_miss").
			Default(0).
			Deprecated("已被 miss_api_value 替代").
			Comment("最新未命中缓存").
			Annotations(entsql.WithComments(true)),

		field.Int64("miss_api_value").
			Default(0).
			Comment("未命中缓存（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("request").
			Default(0).
			Comment("请求次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_request").
			Default(0).
			Deprecated("已被 request_api_value 替代").
			Comment("最新请求次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("request_api_value").
			Default(0).
			Comment("请求次数（API返回值）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the DnsDnsCacheTotal.
func (DnsDnsCacheTotal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> DnsDnsCacheTotal
		edge.From("account", Account.Type).
			Ref("dns_dns_cache_totals").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the DnsDnsCacheTotal.
func (DnsDnsCacheTotal) Indexes() []ent.Index {
	return []ent.Index{}
}
