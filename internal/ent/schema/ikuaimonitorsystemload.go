package schema

import (
	"ikuai/internal/ent/schema/schemamixin"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// IkuaiMonitorSystemLoad holds the schema definition for the IkuaiMonitorSystemLoad entity.
type IkuaiMonitorSystemLoad struct {
	ent.Schema
}

// Annotations of the IkuaiMonitorSystemLoad.
func (IkuaiMonitorSystemLoad) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ikuai_monitor_system_load"},
		schema.Comment("监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端"),
		entsql.WithComments(true),
	}
}

// Mixin of the IkuaiMonitorSystemLoad.
func (IkuaiMonitorSystemLoad) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the IkuaiMonitorSystemLoad.
func (IkuaiMonitorSystemLoad) Fields() []ent.Field {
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

		field.Time("date").
			Default(time.Now).
			Immutable().
			Comment("日期").
			SchemaType(map[string]string{
				dialect.MySQL:    "date",
				dialect.Postgres: "date",
				dialect.SQLite:   "date",
			}).
			Annotations(entsql.WithComments(true)),

		field.Int64("rx_packages").
			Default(0).
			Comment("接收包数").
			Annotations(entsql.WithComments(true)),

		field.Int64("tx_packages").
			Default(0).
			Comment("发送包数").
			Annotations(entsql.WithComments(true)),

		field.Int64("total_packages").
			Default(0).
			Comment("总转发包数"),

		field.Int64("total_packages_daily_delta").
			Default(0).
			Comment("总转发包数（日增长量；相比前一天的 total_packages 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("max_upload").
			Default(0).
			Comment("最大上传速度（字节/秒）").
			Annotations(entsql.WithComments(true)),

		field.Int64("max_download").
			Default(0).
			Comment("最大下载速度（字节/秒）").
			Annotations(entsql.WithComments(true)),

		field.Int64("conn_num").
			Default(0).
			Comment("连接数"),

		field.Int64("conn_num_daily_delta").
			Default(0).
			Comment("连接数（日增长量；相比前一天的 conn_num 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("on_terminal").
			Default(0).
			Comment("在线终端数"),

		field.Int64("on_terminal_daily_delta").
			Default(0).
			Comment("在线终端数（日增长量；相比前一天的 on_terminal 变化，可为负）").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the IkuaiMonitorSystemLoad.
func (IkuaiMonitorSystemLoad) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 IkuaiAccount -> IkuaiMonitorSystemLoad
		edge.From("account", IkuaiAccount.Type).
			Ref("monitor_system_loads").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the IkuaiMonitorSystemLoad.
func (IkuaiMonitorSystemLoad) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号排序
		index.Fields("account_id").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按日期排序
		index.Fields("date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+日期排序
		index.Fields("account_id", "date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
