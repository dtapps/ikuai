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

// SmartDnsStatsTotal holds the schema definition for the SmartDnsStatsTotal entity.
type SmartDnsStatsTotal struct {
	ent.Schema
}

// Annotations of the SmartDnsStatsTotal.
func (SmartDnsStatsTotal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "smartdns_stats_total"},
		schema.Comment("SmartDNS 统计总次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the SmartDnsStatsTotal.
func (SmartDnsStatsTotal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the SmartDnsStatsTotal.
func (SmartDnsStatsTotal) Fields() []ent.Field {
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

		field.Int64("total_query_count").
			Default(0).
			Comment("总查询次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_query_count_api_value").
			Default(0).
			Comment("总查询次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_query_count_last_max").
			Default(0).
			Comment("总查询次数（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_query_count_last_time").
			Optional().
			Comment("总查询次数（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("block_query_count").
			Default(0).
			Comment("被阻止的查询次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("block_query_count_api_value").
			Default(0).
			Comment("被阻止的查询次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("block_query_count_last_max").
			Default(0).
			Comment("被阻止的查询次数（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("block_query_count_last_time").
			Optional().
			Comment("被阻止的查询次数（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Float("cache_hit_rate").
			Default(0).
			Comment("缓存命中率").
			Annotations(entsql.WithComments(true)),

		field.Float("cache_hit_rate_api_value").
			Default(0).
			Comment("缓存命中率（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Float("cache_hit_rate_last_max").
			Default(0).
			Comment("缓存命中率（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("cache_hit_rate_last_time").
			Optional().
			Comment("缓存命中率（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_number").
			Default(0).
			Comment("缓存数量").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_number_api_value").
			Default(0).
			Comment("缓存数量（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_number_last_max").
			Default(0).
			Comment("缓存数量（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("cache_number_last_time").
			Optional().
			Comment("缓存数量（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_memory_size").
			Default(0).
			Comment("缓存内存大小").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_memory_size_api_value").
			Default(0).
			Comment("缓存内存大小（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("cache_memory_size_last_max").
			Default(0).
			Comment("缓存内存大小（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("cache_memory_size_last_time").
			Optional().
			Comment("缓存内存大小（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Float("avg_query_time").
			Default(0).
			Comment("平均查询时间").
			Annotations(entsql.WithComments(true)),

		field.Float("avg_query_time_api_value").
			Default(0).
			Comment("平均查询时间（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Float("avg_query_time_last_max").
			Default(0).
			Comment("平均查询时间（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("avg_query_time_last_time").
			Optional().
			Comment("平均查询时间（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the SmartDnsStatsTotal.
func (SmartDnsStatsTotal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 SmartDnsAccount -> SmartDnsStatsTotal
		edge.From("account", SmartDnsAccount.Type).
			Ref("stats_total").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the SmartDnsStatsTotal.
func (SmartDnsStatsTotal) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
