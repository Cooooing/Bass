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

// NotificationStationTemplateVersion 保存站内信模板历史快照。
type NotificationStationTemplateVersion struct{ ent.Schema }

func (NotificationStationTemplateVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: constant.TablePrefixNotify.String() + "notification_station_template_version"}, entsql.WithComments(true)}
}

func (NotificationStationTemplateVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Int64("rule_id").Comment("通知规则 ID"),
		field.Int64("version").Comment("模板版本号"),
		field.String("title_template").Comment("标题模板快照"),
		field.String("content_template").Comment("内容模板快照"),
		field.Int64("created_by_id").Comment("变更人用户 ID").Default(0),
		field.Int64("updated_by_id").Comment("更新人用户 ID").Default(0),
	}
}

func (NotificationStationTemplateVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{utilent.TimeAuditMixin{}}
}

func (NotificationStationTemplateVersion) Indexes() []ent.Index {
	return []ent.Index{index.Fields("rule_id", "version").Unique()}
}

func (NotificationStationTemplateVersion) Edges() []ent.Edge {
	return []ent.Edge{edge.From("rule", NotificationRule.Type).Ref("station_template_versions").Required().Unique().Field("rule_id")}
}
