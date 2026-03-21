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

// IkuaiMonitorAppFlowProto3List holds the schema definition for the IkuaiMonitorAppFlowProto3List entity.
type IkuaiMonitorAppFlowProto3List struct {
	ent.Schema
}

// Annotations of the IkuaiMonitorAppFlowProto3List.
func (IkuaiMonitorAppFlowProto3List) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_monitor_app_flow_proto3_list"},
		schema.Comment("监控中心 行为洞察 协议列表"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiMonitorAppFlowProto3List.
func (IkuaiMonitorAppFlowProto3List) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiMonitorAppFlowProto3List.
func (IkuaiMonitorAppFlowProto3List) Fields() []ent.Field {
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

		field.Int64("appid").
			Immutable().
			Comment("应用ID").
			Annotations(entsql.WithComments(true)),

		field.String("appname").
			Optional().
			Comment("应用名称").
			Annotations(entsql.WithComments(true)),

		field.String("proto1_id").
			Immutable().
			Comment("协议1ID").
			Annotations(entsql.WithComments(true)),

		field.String("proto1_name").
			Optional().
			Comment("协议1名称").
			Annotations(entsql.WithComments(true)),

		field.String("proto2_id").
			Immutable().
			Comment("协议2ID").
			Annotations(entsql.WithComments(true)),

		field.String("proto2_name").
			Optional().
			Comment("协议2名称").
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

		field.Int64("total").
			Default(0).
			Comment("累计").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_api_value").
			Default(0).
			Comment("累计（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_last_max").
			Default(0).
			Comment("累计（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_last_time").
			Optional().
			Comment("累计（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiMonitorAppFlowProto3List.
func (IkuaiMonitorAppFlowProto3List) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiMonitorAppFlowProto3List
		edge.From("account", IkuaiAccount.Type).
			Ref("monitor_app_flow_proto3_lists").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiMonitorAppFlowProto3List.
func (IkuaiMonitorAppFlowProto3List) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按应用ID+协议1ID+协议2ID排序
		index.Fields("appid", "proto1_id", "proto2_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+应用ID+协议1ID+协议2ID排序
		index.Fields("account_id", "appid", "proto1_id", "proto2_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
