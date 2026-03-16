package schema

import (
	"ikuai/internal/ent/schema/schemamixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Ipv6Stream holds the schema definition for the Ipv6Stream entity.
type Ipv6Stream struct {
	ent.Schema
}

// Annotations of the Ipv6Stream.
func (Ipv6Stream) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ipv6_stream"},
		schema.Comment("监控中心 线路监控 IPv6线路详情"),
		entsql.WithComments(true),
	}
}

// Mixin of the Ipv6Stream.
func (Ipv6Stream) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the Ipv6Stream.
func (Ipv6Stream) Fields() []ent.Field {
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
			Comment("线路").
			Annotations(entsql.WithComments(true)),

		field.Int("conn").
			Default(0).
			Comment("连接数").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_upload").
			Default(0).
			Comment("累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_upload").
			Default(0).
			Deprecated("已被 total_upload_api_value 替代").
			Comment("最新累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_upload_api_value").
			Default(0).
			Comment("累计上行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_download").
			Default(0).
			Comment("累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_raw_download").
			Default(0).
			Deprecated("已被 total_download_api_value 替代").
			Comment("最新累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_download_api_value").
			Default(0).
			Comment("累计下行（API返回值）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the Ipv6Stream.
func (Ipv6Stream) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> Ipv6Stream
		edge.From("account", Account.Type).
			Ref("ipv6_streams").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the Ipv6Stream.
func (Ipv6Stream) Indexes() []ent.Index {
	return []ent.Index{}
}
