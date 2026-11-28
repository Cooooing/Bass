package schema

import (
	"common/pkg/constant"
	utilent "common/pkg/util/ent"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ArticlePinAudit 保存文章置顶状态的不可变版本快照。
type ArticlePinAudit struct {
	ent.Schema
}

func (ArticlePinAudit) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: constant.TablePrefixContent.String() + "article_pin_audits"}, entsql.WithComments(true)}
}

func (ArticlePinAudit) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Int64("article_id").Immutable().Comment("文章 ID"),
		field.Int64("version").Immutable().Comment("文章内严格递增的置顶版本"),
		field.Int32("pin_rank").Immutable().Comment("变更后的置顶排序值"),
		field.Time("pinned_at").Immutable().Nillable().Optional().Comment("当前置顶开始时间"),
		field.Int64("duration").Immutable().Nillable().Optional().Comment("个人置顶时长（纳秒）"),
		field.Int64("points_cost").Immutable().Nillable().Optional().Comment("个人置顶积分成本快照"),
		field.Int64("operator_user_id").Immutable().Comment("本次变更操作人"),
		field.Text("reason").Immutable().Nillable().Optional().Comment("管理置顶变更的可选原因"),
	}
}

func (ArticlePinAudit) Mixin() []ent.Mixin { return []ent.Mixin{utilent.TimeAuditMixin{}} }

func (ArticlePinAudit) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("article_id", "version").Unique(),
		index.Fields("article_id", "created_at", "version"),
	}
}
