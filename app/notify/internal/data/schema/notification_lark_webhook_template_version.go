package schema

import (
	"common/pkg/constant"
	utilent "common/pkg/util/ent"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// NotificationLarkWebhookTemplateVersion 保存 Lark webhook 模板历史快照。
type NotificationLarkWebhookTemplateVersion struct{ ent.Schema }

func (NotificationLarkWebhookTemplateVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: constant.TablePrefixNotify.String() + "notification_lark_webhook_template_version"}, entsql.WithComments(true)}
}

func (NotificationLarkWebhookTemplateVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Int64("rule_id").Comment("通知规则 ID"),
		field.Int64("version").Comment("模板版本号"),
		field.String("webhook_id").Comment("Lark webhook 配置标识快照"),
		field.String("token").Sensitive().Comment("飞书机器人访问令牌快照"),
		field.String("secret").Optional().Nillable().Sensitive().Comment("Lark webhook 签名密钥快照"),
		field.String("msg_type").Default("text").Comment("Lark 消息类型快照"),
		field.String("content_template").Comment("Lark content 对象模板快照"),
		field.Int64("created_by_id").Comment("变更人用户 ID").Default(0),
		field.Int64("updated_by_id").Comment("更新人用户 ID").Default(0),
	}
}

func (NotificationLarkWebhookTemplateVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{utilent.TimeAuditMixin{}}
}

func (NotificationLarkWebhookTemplateVersion) Indexes() []ent.Index {
	return []ent.Index{index.Fields("rule_id", "version").Unique()}
}

func (NotificationLarkWebhookTemplateVersion) Edges() []ent.Edge {
	return []ent.Edge{edge.From("rule", NotificationRule.Type).Ref("lark_webhook_template_versions").Required().Unique().Field("rule_id")}
}
