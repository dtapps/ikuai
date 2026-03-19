package schema

import (
	"ikuai/internal/ent/schema/schemahook"
	"ikuai/internal/ent/schema/schemamixin"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// MonitorMetricRaw holds the schema definition for the MonitorMetricRaw entity.
type MonitorMetricRaw struct {
	ent.Schema
}

// Annotations of the MonitorMetricRaw.
func (MonitorMetricRaw) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_metric_raw"},
		schema.Comment("指标原始采集数据（小时/分钟级）"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorMetricRaw.
func (MonitorMetricRaw) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtLogMixin{},
	}
}

// Fields of the MonitorMetricRaw.
func (MonitorMetricRaw) Fields() []ent.Field {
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

		field.Time("time").
			Default(time.Now).
			Immutable().
			Comment("采集时间").
			Annotations(entsql.WithComments(true)),

		field.Enum("metric_type").
			Values(
				"AdGuardHomeClientTop",
				"AdGuardHomeDnsQuery",
				"AdGuardHomeDomainTop",
				"SmartDnsClientTop",
				"SmartDnsDnsQuery",
				"SmartDnsDomainTop",
				"IkuaiDnsDnsCacheTotal",
				"IkuaiHomepageWanStat",
				"IkuaiIpv6Stream",
				"IkuaiMonitorIfaceIfaceStream",
				"IkuaiMonitorAppFlowProto3List",
				"IkuaiMonitorLanip",
			).
			Immutable().
			Comment("业务逻辑表名").
			Annotations(entsql.WithComments(true)),

		field.Enum("sub_type").
			Values(
				"Count",
				"Hit",
				"Miss",
				"Request",
				"Total",
				"TotalUpload",
				"TotalDownload",
				"TotalUp",
				"TotalDown",
				"TodayTotal",
			).
			Immutable().
			Comment("具体的列名").
			Annotations(entsql.WithComments(true)),

		field.String("identifier").
			NotEmpty().
			Immutable().
			Comment("唯一标识").
			Annotations(entsql.WithComments(true)),

		field.Int64("value").
			Default(0).
			Comment("接口原始值 current").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the MonitorMetricRaw.
func (MonitorMetricRaw) Edges() []ent.Edge {
	return nil
}

// Indexes of the MonitorMetricRaw.
func (MonitorMetricRaw) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id", "identifier", "metric_type", "sub_type", "time").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}

// Hooks of the MonitorMetricRaw.
func (MonitorMetricRaw) Hooks() []ent.Hook {
	return []ent.Hook{
		schemahook.MonitorMetricRawDataHook(),
	}
}
