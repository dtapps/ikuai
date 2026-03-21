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

// IkuaiHomepageWanStat holds the schema definition for the IkuaiHomepageWanStat entity.
type IkuaiHomepageWanStat struct {
	ent.Schema
}

// Annotations of the IkuaiHomepageWanStat.
func (IkuaiHomepageWanStat) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_homepage_wan_stat"},
		schema.Comment("系统概览 WAN信息"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiHomepageWanStat.
func (IkuaiHomepageWanStat) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiHomepageWanStat.
func (IkuaiHomepageWanStat) Fields() []ent.Field {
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

		field.String("interface").
			NotEmpty().
			Immutable().
			Comment("接口名称").
			Annotations(entsql.WithComments(true)),

		field.String("parent_interface").
			Optional().
			Comment("父接口").
			Annotations(entsql.WithComments(true)),

		field.String("ip_addr").
			Optional().
			Comment("IP 地址").
			Annotations(entsql.WithComments(true)),

		field.String("gateway").
			Optional().
			Comment("网关").
			Annotations(entsql.WithComments(true)),

		field.String("internet").
			Optional().
			Comment("接入方式").
			Annotations(entsql.WithComments(true)),

		field.String("auto_switch").
			Optional().
			Comment("自动切换").
			Annotations(entsql.WithComments(true)),

		field.String("result").
			Optional().
			Comment("检测结果").
			Annotations(entsql.WithComments(true)),

		field.String("errmsg").
			Optional().
			Comment("错误信息").
			Annotations(entsql.WithComments(true)),

		field.String("comment").
			Optional().
			Comment("备注").
			Annotations(entsql.WithComments(true)),

		field.String("isp").
			Optional().
			Comment("运营商").
			Annotations(entsql.WithComments(true)),

		field.Float("rtt").
			Default(0).
			Comment("延迟 (ms)").
			Annotations(entsql.WithComments(true)),

		field.Int64("total").
			Default(0).
			Comment("累计总流量").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_api_value").
			Default(0).
			Comment("累计总流量（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_last_max").
			Default(0).
			Comment("累计总流量（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_last_time").
			Optional().
			Comment("累计总流量（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiHomepageWanStat.
func (IkuaiHomepageWanStat) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiHomepageWanStat
		edge.From("account", IkuaiAccount.Type).
			Ref("homepage_wan_stats").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiHomepageWanStat.
func (IkuaiHomepageWanStat) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按接口排序
		index.Fields("interface").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+接口排序
		index.Fields("account_id", "interface").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
