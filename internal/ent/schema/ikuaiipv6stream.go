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

// IkuaiIpv6Stream holds the schema definition for the IkuaiIpv6Stream entity.
type IkuaiIpv6Stream struct {
	ent.Schema
}

// Annotations of the IkuaiIpv6Stream.
func (IkuaiIpv6Stream) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_ipv6_stream"},
		schema.Comment("监控中心 线路监控 IPv6线路详情"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiIpv6Stream.
func (IkuaiIpv6Stream) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiIpv6Stream.
func (IkuaiIpv6Stream) Fields() []ent.Field {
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
			Comment("线路").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_upload").
			Default(0).
			Comment("累计上行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_upload_api_value").
			Default(0).
			Comment("累计上行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_upload_last_max").
			Default(0).
			Comment("累计上行（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_upload_last_time").
			Optional().
			Comment("累计上行（上次计算时间）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_download").
			Default(0).
			Comment("累计下行").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_download_api_value").
			Default(0).
			Comment("累计下行（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_download_last_max").
			Default(0).
			Comment("累计下行（历史最大值）").
			Annotations(entsql.WithComments(true)),

		field.Time("total_download_last_time").
			Optional().
			Comment("累计下行（上次计算时间）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiIpv6Stream.
func (IkuaiIpv6Stream) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiIpv6Stream
		edge.From("account", IkuaiAccount.Type).
			Ref("ipv6_streams").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiIpv6Stream.
func (IkuaiIpv6Stream) Indexes() []ent.Index {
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
