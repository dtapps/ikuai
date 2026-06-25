package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// IkuaiAccount holds the schema definition for the IkuaiAccount entity.
type IkuaiAccount struct {
	ent.Schema
}

// Annotations of the IkuaiAccount.
func (IkuaiAccount) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_account"},
		schema.Comment("账号"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiAccount.
func (IkuaiAccount) Mixin() []ent.Mixin {
	return []ent.Mixin{}
}

// Fields of the IkuaiAccount.
func (IkuaiAccount) Fields() []ent.Field {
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
			Comment("管理地址，如 http://192.168.1.1 或 https://ikuai.example.com").
			Annotations(entsql.WithComments(true)),

		field.String("username").
			Optional().
			Comment("登录用户名").
			Annotations(entsql.WithComments(true)),

		field.String("password").
			Optional().
			Sensitive().
			Comment("登录密码").
			Annotations(entsql.WithComments(true)),

		field.String("token").
			Optional().
			Sensitive().
			Comment("Token").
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

// Edges of the IkuaiAccount.
func (IkuaiAccount) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiHomepageWanStat
		edge.To("homepage_wan_stats", IkuaiHomepageWanStat.Type).
			Comment("关联的WAN接口").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiHomepageWanStat 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiMonitorIfaceIfaceStream
		edge.To("monitor_iface_iface_streams", IkuaiMonitorIfaceIfaceStream.Type).
			Comment("关联的接口流量统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiMonitorIfaceIfaceStream 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiIpv6Stream
		edge.To("ipv6_streams", IkuaiIpv6Stream.Type).
			Comment("关联的IPv6流量统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiIpv6Stream 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiMonitorSystemLoad
		edge.To("monitor_system_loads", IkuaiMonitorSystemLoad.Type).
			Comment("关联的负载监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiMonitorSystemLoad 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiMonitorAppFlowProto3List
		edge.To("monitor_app_flow_proto3_lists", IkuaiMonitorAppFlowProto3List.Type).
			Comment("关联的应用流量协议3列表监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiMonitorAppFlowProto3List 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiDnsDnsCache
		edge.To("dns_dns_caches", IkuaiDnsDnsCache.Type).
			Comment("关联的DNS缓存").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiDnsDnsCache 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiDnsDnsCacheTotal
		edge.To("dns_dns_cache_totals", IkuaiDnsDnsCacheTotal.Type).
			Comment("关联的DNS缓存统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiDnsDnsCacheTotal 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 IkuaiAccount -> IkuaiMonitorLanip
		edge.To("monitor_lanips", IkuaiMonitorLanip.Type).
			Comment("关联的终端监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 IkuaiAccount 时，其所有 IkuaiMonitorLanip 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiAccount.
func (IkuaiAccount) Indexes() []ent.Index {
	return []ent.Index{}
}
