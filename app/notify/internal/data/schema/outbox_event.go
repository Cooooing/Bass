package schema

import (
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	utilent "common/pkg/util/ent"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OutboxEvent 保存通知事件，直到 JetStream 确认发布。
type OutboxEvent struct {
	ent.Schema
}

func (OutboxEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: constant.TablePrefixNotify.String() + "outbox_events"},
		entsql.WithComments(true),
		entsql.Check(commonenum.EventSubjectCheck("subject", commonenum.EventStreamConfigFor(commonenum.EventStreamNotifyDeliveries).Subjects)),
	}
}

func (OutboxEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.String("event_id").NotEmpty().Unique().Comment("事件幂等 ID"),
		field.String("subject").NotEmpty().Comment("NATS 主题"),
		field.Text("payload").NotEmpty().Comment("JSON 编码后的通用 Event"),
		field.JSON("headers", map[string]string{}).Default(map[string]string{}).Comment("消息头"),
		field.Enum("status").Values(commonenum.OutboxEventStatusMap.EnumValues()...).Default(commonenum.OutboxEventStatusPending.String()).Comment("投递状态"),
		field.Int32("retry_count").Default(0).Comment("投递重试次数"),
		field.String("last_error").Optional().Nillable().Comment("最近一次投递失败原因摘要"),
		field.Time("published_at").Optional().Nillable().Comment("发布时间"),
	}
}

func (OutboxEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{utilent.TimeAuditMixin{}}
}

func (OutboxEvent) Indexes() []ent.Index {
	return []ent.Index{index.Fields("status", "id").StorageKey("notify_outbox_events_status_id")}
}
