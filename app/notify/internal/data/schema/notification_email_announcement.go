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

// NotificationEmailAnnouncement 保存邮件公告批次及创建审计。
type NotificationEmailAnnouncement struct {
	ent.Schema
}

func (NotificationEmailAnnouncement) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: constant.TablePrefixNotify.String() + "notification_email_announcement"},
		entsql.WithComments(true),
	}
}

func (NotificationEmailAnnouncement) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Bool("is_global").Comment("是否在发送时解析所有正常账号").Default(false),
		field.JSON("user_ids", []int64{}).Comment("定向公告收件人用户 ID"),
		field.String("subject").Comment("邮件主题"),
		field.Text("html_body").Comment("邮件 HTML 正文"),
		field.Time("scheduled_at").Comment("计划发送时间").Optional().Nillable(),
		field.Int64("created_by_id").Comment("创建人用户 ID").Default(0),
		field.Time("created_at").Comment("创建时间").Default(time.Now).Immutable(),
	}
}

func (NotificationEmailAnnouncement) Indexes() []ent.Index {
	return []ent.Index{index.Fields("created_at", "id")}
}
