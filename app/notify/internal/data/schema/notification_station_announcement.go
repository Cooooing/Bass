package schema

import (
	"time"

	"common/pkg/constant"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// NotificationStationAnnouncement 保存站内信公告批次及其发送审计。
type NotificationStationAnnouncement struct {
	ent.Schema
}

func (NotificationStationAnnouncement) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: constant.TablePrefixNotify.String() + "notification_station_announcement"},
		entsql.WithComments(true),
	}
}

func (NotificationStationAnnouncement) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Bool("is_global").Comment("是否在发送时解析所有正常账号").Default(false),
		field.JSON("user_ids", []int64{}).Comment("定向公告收件人用户 ID"),
		field.String("title").Comment("公告标题"),
		field.String("content").Comment("公告 Markdown 正文"),
		field.Time("scheduled_at").Comment("计划发送时间").Optional().Nillable(),
		field.Int64("created_by_id").Comment("创建人用户 ID").Default(0),
		field.Time("created_at").Comment("创建时间").Default(time.Now).Immutable(),
	}
}

func (NotificationStationAnnouncement) Indexes() []ent.Index {
	return []ent.Index{index.Fields("created_at", "id")}
}
