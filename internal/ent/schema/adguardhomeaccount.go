package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// AdGuardHomeAccount holds the schema definition for the AdGuardHomeAccount entity.
type AdGuardHomeAccount struct {
	ent.Schema
}

// Annotations of the AdGuardHomeAccount.
func (AdGuardHomeAccount) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "adguardhome_account"},
		schema.Comment("AdGuardHome账号"),
		entsql.WithComments(true),
	}
}

// Mixin of the AdGuardHomeAccount.
func (AdGuardHomeAccount) Mixin() []ent.Mixin {
	return []ent.Mixin{}
}

// Fields of the AdGuardHomeAccount.
func (AdGuardHomeAccount) Fields() []ent.Field {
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
			Comment("管理地址，如 http://192.168.1.1 或 https://adguardhome.example.com").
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

// Edges of the AdGuardHomeAccount.
func (AdGuardHomeAccount) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 AdGuardHomeAccount -> AdGuardHomeClientTop
		edge.To("client_tops", AdGuardHomeClientTop.Type).
			Comment("关联的客户端Top").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 AdGuardHomeClientTop 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 AdGuardHomeAccount -> AdGuardHomeDomainTop
		edge.To("domain_tops", AdGuardHomeDomainTop.Type).
			Comment("关联的域名Top").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 AdGuardHomeDomainTop 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 AdGuardHomeAccount -> AdGuardHomeDailyStats
		edge.To("daily_stats", AdGuardHomeDailyStats.Type).
			Comment("关联的每日统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 AdGuardHomeDailyStats 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 AdGuardHomeAccount -> AdGuardHomeStatsTotal
		edge.To("stats_total", AdGuardHomeStatsTotal.Type).
			Comment("关联的统计总次数").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 AdGuardHomeStatsTotal 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),
	}
}

// Indexes of the AdGuardHomeAccount.
func (AdGuardHomeAccount) Indexes() []ent.Index {
	return []ent.Index{}
}
