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

// SmartDnsDnsQuery holds the schema definition for the SmartDnsDnsQuery entity.
type SmartDnsDnsQuery struct {
	ent.Schema
}

// Annotations of the SmartDnsDnsQuery.
func (SmartDnsDnsQuery) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "smart_dns_dns_query"},
		schema.Comment("SmartDNS DNS查询次数"),
		entsql.WithComments(true),
	}
}

// Mixin of the SmartDnsDnsQuery.
func (SmartDnsDnsQuery) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the SmartDnsDnsQuery.
func (SmartDnsDnsQuery) Fields() []ent.Field {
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

		field.Int64("count").
			Default(0).
			Comment("查询次数").
			Annotations(entsql.WithComments(true)),

		field.Int64("count_api_value").
			Default(0).
			Comment("查询次数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("count_daily_delta").
			Default(0).
			Comment("查询次数（日增长量；相比前一天的 count 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("count_last_max").
			Default(0).
			Comment("查询次数（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("count_last_time").
			Optional().
			Comment("查询次数（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the SmartDnsDnsQuery.
func (SmartDnsDnsQuery) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 SmartDnsAccount -> SmartDnsDnsQuery
		edge.From("account", SmartDnsAccount.Type).
			Ref("dns_queries").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the SmartDnsDnsQuery.
func (SmartDnsDnsQuery) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按日期排序
		index.Fields("date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+日期排序
		index.Fields("account_id", "date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
