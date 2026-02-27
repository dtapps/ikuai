package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// WanInterface holds the schema definition for the WanInterface entity.
type WanInterface struct {
	ent.Schema
}

// Annotations of the WanInterface.
func (WanInterface) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "wan_interface"},
		schema.Comment("WAN 接口"),
		entsql.WithComments(true),
	}
}

// Mixin of the WanInterface.
func (WanInterface) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the WanInterface.
func (WanInterface) Fields() []ent.Field {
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
			Comment("接口名称"),

		field.String("parent_interface").
			Optional().
			Comment("父接口"),

		field.String("ip_addr").
			Optional().
			Comment("IP 地址"),

		field.String("gateway").
			Optional().
			Comment("网关"),

		field.String("internet").
			Optional().
			Comment("接入方式"),

		field.String("auto_switch").
			Optional().
			Comment("自动切换"),

		field.String("result").
			Optional().
			Comment("检测结果"),

		field.String("errmsg").
			Optional().
			Comment("错误信息"),

		field.String("comment").
			Optional().
			Comment("备注"),

		field.String("isp").
			Optional().
			Comment("运营商"),

		field.Float("rtt").
			Default(0).
			Comment("延迟 (ms)"),

		field.Int64("total").
			Default(0).
			Comment("累计总流量 (bytes)"),
	}
}

// Edges of the WanInterface.
func (WanInterface) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> WanInterface
		edge.From("account", Account.Type).
			Ref("wan_interfaces").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the WanInterface.
func (WanInterface) Indexes() []ent.Index {
	return []ent.Index{}
}
