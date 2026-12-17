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

// NotificationTencentSMSTemplateVersion 保存腾讯云短信模板历史快照。
type NotificationTencentSMSTemplateVersion struct{ ent.Schema }

func (NotificationTencentSMSTemplateVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: constant.TablePrefixNotify.String() + "notification_tencent_sms_template_version"}, entsql.WithComments(true)}
}

func (NotificationTencentSMSTemplateVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Int64("rule_id").Comment("通知规则 ID"),
		field.Int64("version").Comment("模板版本号"),
		field.String("sms_sdk_app_id").Comment("腾讯云短信应用 ID 快照"),
		field.String("sign_name").Comment("短信签名快照"),
		field.String("provider_template_id").Comment("腾讯云模板 ID 快照"),
		field.JSON("param_templates", []string{}).Comment("有序模板参数模板快照"),
		field.Int64("created_by_id").Comment("变更人用户 ID").Default(0),
		field.Int64("updated_by_id").Comment("更新人用户 ID").Default(0),
	}
}

func (NotificationTencentSMSTemplateVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{utilent.TimeAuditMixin{}}
}

func (NotificationTencentSMSTemplateVersion) Indexes() []ent.Index {
	return []ent.Index{index.Fields("rule_id", "version").Unique()}
}

func (NotificationTencentSMSTemplateVersion) Edges() []ent.Edge {
	return []ent.Edge{edge.From("rule", NotificationRule.Type).Ref("tencent_sms_template_versions").Required().Unique().Field("rule_id")}
}
