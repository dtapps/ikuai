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

// MonitorSystemOnTerminal holds the schema definition for the MonitorSystemOnTerminal entity.
type MonitorSystemOnTerminal struct {
	ent.Schema
}

// Annotations of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "monitor_system_on_terminal"},
		schema.Comment("监控中心 负载监控 在线终端"),
		entsql.WithComments(true),
	}
}

// Mixin of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Mixin() []ent.Mixin {
	return []ent.Mixin{
		schemamixin.AtMixin{},
	}
}

// Fields of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Fields() []ent.Field {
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

		field.Int64("on_terminal").
			Default(0).
			Comment("在线终端数"),

		field.Int64("on_terminal_api_value").
			Default(0).
			Comment("在线终端数（API返回值）").
			Annotations(entsql.WithComments(true)),

		field.Int64("on_terminal_daily_delta").
			Default(0).
			Comment("在线终端数（日增长量；相比前一天的 on_terminal 变化，可为负）").
			Annotations(entsql.WithComments(true)),

		field.Int64("last_max").
			Default(0).
			Comment("历史最大值").
			Annotations(entsql.WithComments(true)),

		field.Time("last_time").
			Optional().
			Comment("上次计算时间").
			Annotations(entsql.WithComments(true)),
	}
}

// Edges of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Edges() []ent.Edge {
	return []ent.Edge{
		// 一对多 Account -> MonitorSystemOnTerminal
		edge.From("account", Account.Type).
			Ref("monitor_system_on_terminals").
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Comment("关联的账号").
			Annotations(entsql.WithComments(true)),
	}
}

// Indexes of the MonitorSystemOnTerminal.
func (MonitorSystemOnTerminal) Indexes() []ent.Index {
	return []ent.Index{
		// 按创建时间排序
		index.Fields("created_at").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按日期排序
		index.Fields("date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),

		// 按账号+日期排序
		index.Fields("account_id", "date").
			Annotations(entsql.Desc(), entsql.WithComments(true)),
	}
}
