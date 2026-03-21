package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// SmartDnsAccount holds the schema definition for the SmartDnsAccount entity.
type SmartDnsAccount struct {
	ent.Schema
}

// Annotations of the SmartDnsAccount.
func (SmartDnsAccount) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "smart_dns_account"},
		schema.Comment("SmartDNS账号"),
		entsql.WithComments(true),
	}
}

// Mixin of the SmartDnsAccount.
func (SmartDnsAccount) Mixin() []ent.Mixin {
	return []ent.Mixin{}
}

// Fields of the SmartDnsAccount.
func (SmartDnsAccount) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			StorageKey("id"). // 用 id 覆盖 框架的 id
			Positive().       // 正数
			Immutable().
			Comment("序号").
			Annotations(entsql.WithComments(true)),

		field.String("name").
			NotEmpty().
			MaxLen(64).
			Comment("设备名称/备注，如：总部-电信, 分店-联通").
			Annotations(entsql.WithComments(true)),

		field.String("base_url").
			NotEmpty().
			MaxLen(256).
			Comment("管理地址，如 http://192.168.1.1:6080 或 https://smartdns.example.com").
			Annotations(entsql.WithComments(true)),

		field.String("username").
			NotEmpty().
			Comment("登录用户名").
			Annotations(entsql.WithComments(true)),

		field.String("password").
			NotEmpty().
			Sensitive().
			Comment("登录密码").
			Annotations(entsql.WithComments(true)),

		field.String("version").
			Optional().
			Comment("版本").
			Annotations(entsql.WithComments(true)),

		field.Bool("is_online").
			Default(false).
			Comment("是否在线").
			Annotations(entsql.WithComments(true)),

		field.String("remark").
			Optional().
			Comment("备注").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the SmartDnsAccount.
func (SmartDnsAccount) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 SmartDnsAccount -> SmartDnsClientTop
		edge.To("client_tops", SmartDnsClientTop.Type).
			Comment("关联的客户端Top").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 SmartDnsClientTop 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 SmartDnsAccount -> SmartDnsDomainTop
		edge.To("domain_tops", SmartDnsDomainTop.Type).
			Comment("关联的域名Top").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 SmartDnsDomainTop 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 SmartDnsAccount -> SmartDnsDailyStats
		edge.To("daily_stats", SmartDnsDailyStats.Type).
			Comment("关联的每日统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 SmartDnsDailyStats 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 SmartDnsAccount -> SmartDnsStatsTotal
		edge.To("stats_total", SmartDnsStatsTotal.Type).
			Comment("关联的统计总览").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 SmartDnsStatsTotal 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),
	}
}

// Indexes of the SmartDnsAccount.
func (SmartDnsAccount) Indexes() []ent.Index {
	return []ent.Index{}
}
