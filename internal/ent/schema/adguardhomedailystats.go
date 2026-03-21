package schema

import (
	"ikuai/internal/ent/schema/schemamixin"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AdGuardHomeDailyStats holds the schema definition for the AdGuardHomeDailyStats entity.
type AdGuardHomeDailyStats struct {
	ent.Schema
}

// Annotations of the AdGuardHomeDailyStats.
func (AdGuardHomeDailyStats) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "adguardhome_daily_stats"},
		schema.Comment("AdGuardHome 日统计次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the AdGuardHomeDailyStats.
func (AdGuardHomeDailyStats) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the AdGuardHomeDailyStats.
func (AdGuardHomeDailyStats) Fields() []ent.Field {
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

		field.Time("date").
			Default(time.Now).
			Immutable().
			Comment("日期").
			SchemaType(map[string]string{
				dialect.MySQL:    "date",
				dialect.Postgres: "date",
				dialect.SQLite:   "date",
			}).
			Annotations(entsql.WithComments(true)),

		field.Int64("dns_queries").
			Default(0).
			Comment("DNS 查询").
			Annotations(entsql.WithComments(true)),

		field.Int64("dns_queries_daily_delta").
			Default(0).
			Comment("DNS 查询（日增长量；相比前一天的 dns_queries 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("blocked_filtering").
			Default(0).
			Comment("已被过滤器拦截").
			Annotations(entsql.WithComments(true)),

		field.Int64("blocked_filtering_daily_delta").
			Default(0).
			Comment("已被过滤器拦截（日增长量；相比前一天的 blocked_filtering 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safebrowsing").
			Default(0).
			Comment("被拦截的恶意/钓鱼网站").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_safebrowsing_daily_delta").
			Default(0).
			Comment("被拦截的恶意/钓鱼网站（日增长量；相比前一天的 replaced_safebrowsing 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_parental").
			Default(0).
			Comment("被拦截的成人网站").
			Annotations(entsql.WithComments(true)),

		field.Int64("replaced_parental_daily_delta").
			Default(0).
			Comment("被拦截的成人网站（日增长量；相比前一天的 replaced_parental 变化，可为负）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the AdGuardHomeDailyStats.
func (AdGuardHomeDailyStats) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 AdGuardHomeAccount -> AdGuardHomeDailyStats
		edge.From("account", AdGuardHomeAccount.Type).
			Ref("daily_stats").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the AdGuardHomeDailyStats.
func (AdGuardHomeDailyStats) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按日期排序
		index.Fields("date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+日期排序
		index.Fields("account_id", "date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
