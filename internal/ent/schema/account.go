package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Account holds the schema definition for the Account entity.
type Account struct {
	ent.Schema
}

// Annotations of the Account.
func (Account) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "account"},
		schema.Comment("账号"),
		entsql.WithComments(true),
	}
}

// Mixin of the Account.
func (Account) Mixin() []ent.Mixin {
	return []ent.Mixin{}
}

// Fields of the Account.
func (Account) Fields() []ent.Field {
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
			NotEmpty().
			Comment("登录用户名").
			Annotations(entsql.WithComments(true)),

		field.String("password").
			NotEmpty().
			Sensitive().
			Comment("登录密码").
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

// Edges of the Account.
func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> HomepageWanStat
		edge.To("homepage_wan_stats", HomepageWanStat.Type).
			Comment("关联的WAN接口").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 HomepageWanStat 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorIfaceIfaceStream
		edge.To("monitor_iface_iface_streams", MonitorIfaceIfaceStream.Type).
			Comment("关联的接口流量统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorIfaceIfaceStream 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> Ipv6Stream
		edge.To("ipv6_streams", Ipv6Stream.Type).
			Comment("关联的IPv6流量统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 Ipv6Stream 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorSystemConnNum
		edge.To("monitor_system_conn_nums", MonitorSystemConnNum.Type).
			Comment("关联的连接数监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorConnNum 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorSystemOnTerminal
		edge.To("monitor_system_on_terminals", MonitorSystemOnTerminal.Type).
			Comment("关联的在线终端监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorOnTerminal 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorAppFlowProto3List
		edge.To("monitor_app_flow_proto3_lists", MonitorAppFlowProto3List.Type).
			Comment("关联的应用流量协议3列表监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorAppFlowProto3List 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> DnsDnsCache
		edge.To("dns_dns_caches", DnsDnsCache.Type).
			Comment("关联的DNS缓存").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 DnsDnsCache 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> DnsDnsCacheTotal
		edge.To("dns_dns_cache_totals", DnsDnsCacheTotal.Type).
			Comment("关联的DNS缓存统计").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 DnsDnsCacheTotal 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorSystemRateStat
		edge.To("monitor_system_rate_stats", MonitorSystemRateStat.Type).
			Comment("关联的负载监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorSystemRateStat 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),

		// 一对多 Account -> MonitorLanip
		edge.To("monitor_lanips", MonitorLanip.Type).
			Comment("关联的终端监控").
			Annotations(entsql.Annotation{
				// 级联删除：删除 Account 时，其所有 MonitorLanip 记录也应删除
				OnDelete: entsql.Cascade,
			}, entsql.WithComments(true)),
	}
}

// Indexes of the Account.
func (Account) Indexes() []ent.Index {
	return []ent.Index{}
}
