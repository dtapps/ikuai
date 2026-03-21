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

// IkuaiMonitorLanip holds the schema definition for the IkuaiMonitorLanip entity.
type IkuaiMonitorLanip struct {
	ent.Schema
}

// Annotations of the IkuaiMonitorLanip.
func (IkuaiMonitorLanip) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_monitor_lanip"},
		schema.Comment("监控中心 终端监控"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiMonitorLanip.
func (IkuaiMonitorLanip) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiMonitorLanip.
func (IkuaiMonitorLanip) Fields() []ent.Field {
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

		field.String("termname").
			Optional().
			Comment("名称").
			Annotations(entsql.WithComments(true)),

		field.String("ip_addr").
			Optional().
			Comment("IP").
			Annotations(entsql.WithComments(true)),

		field.String("link_addr").
			Optional().
			Comment("连接地址").
			Annotations(entsql.WithComments(true)),

		field.Enum("ip_version").
			Values("4", "6").
			Default("4").
			Immutable().
			Comment("IP版本").
			Annotations(entsql.WithComments(true)),

		field.String("mac").
			NotEmpty().
			Immutable().
			Comment("MAC").
			Annotations(entsql.WithComments(true)),

		field.String("interface").
			Optional().
			Comment("连接方式").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up").
			Default(0).
			Comment("累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up_api_value").
			Default(0).
			Comment("累计上行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up_last_max").
			Default(0).
			Comment("累计上行（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_up_last_time").
			Optional().
			Comment("累计上行（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down").
			Default(0).
			Comment("累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down_api_value").
			Default(0).
			Comment("累计下行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down_last_max").
			Default(0).
			Comment("累计下行（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_down_last_time").
			Optional().
			Comment("累计下行（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("today_total").
			Default(0).
			Comment("今日累计").
			Annotations(entsql.WithComments(true)),

		field.Int64("today_total_api_value").
			Default(0).
			Comment("今日累计（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("today_total_last_max").
			Default(0).
			Comment("今日累计（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("today_total_last_time").
			Optional().
			Comment("今日累计（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Time("uptime").
			Optional().
			Comment("连接时间").
			Annotations(entsql.WithComments(true)),

		field.Time("logout_time").
			Optional().
			Comment("退出时间").
			Annotations(entsql.WithComments(true)),

		field.String("client_type").
			Optional().
			Comment("客户端类型").
			Annotations(entsql.WithComments(true)),

		field.Int64("client_typeid").
			Optional().
			Comment("客户端类型id").
			Annotations(entsql.WithComments(true)),

		field.String("client_vendor").
			Optional().
			Comment("客户端厂商").
			Annotations(entsql.WithComments(true)),

		field.String("client_model").
			Optional().
			Comment("客户端型号").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiMonitorLanip.
func (IkuaiMonitorLanip) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiMonitorLanip
		edge.From("account", IkuaiAccount.Type).
			Ref("monitor_lanips").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiMonitorLanip.
func (IkuaiMonitorLanip) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按MAC+IP版本排序
		index.Fields("mac", "ip_version").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+MAC+IP版本排序
		index.Fields("account_id", "mac", "ip_version").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
