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

// AdGuardHomeStatsTotal holds the schema definition for the AdGuardHomeStatsTotal entity.
type AdGuardHomeStatsTotal struct {
	ent.Schema
}

// Annotations of the AdGuardHomeStatsTotal.
func (AdGuardHomeStatsTotal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "adguardhome_stats_total"},
		schema.Comment("AdGuardHome 统计总次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the AdGuardHomeStatsTotal.
func (AdGuardHomeStatsTotal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the AdGuardHomeStatsTotal.
func (AdGuardHomeStatsTotal) Fields() []ent.Field {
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

		field.Int64("dns_queries").
			Default(0).
			Comment("DNS 查询").
			Annotations(entsql.WithComments(true)),

		field.Int64("dns_queries_api_value").
			Default(0).
			Comment("DNS 查询（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("dns_queries_last_max").
			Default(0).
			Comment("DNS 查询（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("dns_queries_last_time").
			Optional().
			Comment("DNS 查询（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("blocked_filtering").
			Default(0).
			Comment("已被过滤器拦截").
			Annotations(entsql.WithComments(true)),

		field.Int64("blocked_filtering_api_value").
			Default(0).
			Comment("已被过滤器拦截（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("blocked_filtering_last_max").
			Default(0).
			Comment("已被过滤器拦截（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("blocked_filtering_last_time").
			Optional().
			Comment("已被过滤器拦截（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safebrowsing").
			Default(0).
			Comment("被拦截的恶意/钓鱼网站").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safebrowsing_api_value").
			Default(0).
			Comment("被拦截的恶意/钓鱼网站（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safebrowsing_last_max").
			Default(0).
			Comment("被拦截的恶意/钓鱼网站（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("replaced_safebrowsing_last_time").
			Optional().
			Comment("被拦截的恶意/钓鱼网站（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_parental").
			Default(0).
			Comment("被拦截的成人网站").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_parental_api_value").
			Default(0).
			Comment("被拦截的成人网站（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_parental_last_max").
			Default(0).
			Comment("被拦截的成人网站（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("replaced_parental_last_time").
			Optional().
			Comment("被拦截的成人网站（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safesearch").
			Default(0).
			Comment("强制安全搜索").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safesearch_api_value").
			Default(0).
			Comment("强制安全搜索（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safesearch_last_max").
			Default(0).
			Comment("强制安全搜索（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("replaced_safesearch_last_time").
			Optional().
			Comment("强制安全搜索（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the AdGuardHomeStatsTotal.
func (AdGuardHomeStatsTotal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 AdGuardHomeAccount -> AdGuardHomeStatsTotal
		edge.From("account", AdGuardHomeAccount.Type).
			Ref("stats_total").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the AdGuardHomeStatsTotal.
func (AdGuardHomeStatsTotal) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
