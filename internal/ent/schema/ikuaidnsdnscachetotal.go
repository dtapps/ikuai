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

// IkuaiDnsDnsCacheTotal holds the schema definition for the IkuaiDnsDnsCacheTotal entity.
type IkuaiDnsDnsCacheTotal struct {
	ent.Schema
}

// Annotations of the IkuaiDnsDnsCacheTotal.
func (IkuaiDnsDnsCacheTotal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_dns_dns_cache_total"},
		schema.Comment("网络配置 DNS服务 累计请求次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiDnsDnsCacheTotal.
func (IkuaiDnsDnsCacheTotal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiDnsDnsCacheTotal.
func (IkuaiDnsDnsCacheTotal) Fields() []ent.Field {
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

		field.Int64("hit_api_value").
			Default(0).
			Comment("命中缓存（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("hit_last_max").
			Default(0).
			Comment("命中缓存（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("hit_last_time").
			Optional().
			Comment("命中缓存（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("miss").
			Default(0).
			Comment("未命中缓存").
			Annotations(entsql.WithComments(true)),

		field.Int64("miss_api_value").
			Default(0).
			Comment("未命中缓存（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("miss_last_max").
			Default(0).
			Comment("未命中缓存（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("miss_last_time").
			Optional().
			Comment("未命中缓存（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("request").
			Default(0).
			Comment("请求次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("request_api_value").
			Default(0).
			Comment("请求次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("request_last_max").
			Default(0).
			Comment("请求次数（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("request_last_time").
			Optional().
			Comment("请求次数（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiDnsDnsCacheTotal.
func (IkuaiDnsDnsCacheTotal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiDnsDnsCacheTotal
		edge.From("account", IkuaiAccount.Type).
			Ref("dns_dns_cache_totals").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiDnsDnsCacheTotal.
func (IkuaiDnsDnsCacheTotal) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
