package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MonitorAppFlowProto3List holds the schema definition for the MonitorAppFlowProto3List entity.
type MonitorAppFlowProto3List struct {
	ent.Schema
}

// Annotations of the MonitorAppFlowProto3List.
func (MonitorAppFlowProto3List) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_app_flow_proto3_list"},
		schema.Comment("监控中心 行为洞察 协议列表"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorAppFlowProto3List.
func (MonitorAppFlowProto3List) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the MonitorAppFlowProto3List.
func (MonitorAppFlowProto3List) Fields() []ent.Field {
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

		field.Int64("conn_cnt").
			Default(0).
			Comment("连接数").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up").
			Default(0).
			Comment("累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_up").
			Default(0).
			Deprecated("已被 total_up_api_value 替代").
			Comment("最新上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_up_api_value").
			Default(0).
			Comment("累计上行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down").
			Default(0).
			Comment("累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_down").
			Default(0).
			Deprecated("已被 total_down_api_value 替代").
			Comment("最新下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_down_api_value").
			Default(0).
			Comment("累计下行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total").
			Default(0).
			Comment("累计").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_total").
			Default(0).
			Deprecated("已被 total_api_value 替代").
			Comment("最新累计").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_api_value").
			Default(0).
			Comment("累计（API返回值）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the MonitorAppFlowProto3List.
func (MonitorAppFlowProto3List) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorAppFlowProto3List
		edge.From("account", Account.Type).
			Ref("monitor_app_flow_proto3_lists").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the MonitorAppFlowProto3List.
func (MonitorAppFlowProto3List) Indexes() []ent.Index {
	return []ent.Index{}
}
