package schema

import (
	"common/pkg/constant"
	utilent "common/pkg/util/ent"

	contentenum "content/internal/enum"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Article 定义文章实体。
type Article struct {
	ent.Schema
}

func (Article) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table: constant.TablePrefixContent.String() + "articles",
		},
		entsql.WithComments(true),
	}
}

func (Article) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.String("title").Comment("标题").NotEmpty(),
		field.Text("content").Comment("正文内容").NotEmpty(),
		field.String("cover_image_url").Comment("封面图片 URL").Nillable().Optional(),
		field.Bool("has_postscript").Comment("是否有附言").Default(false),
		field.Text("reward_content").Comment("打赏区内容").Nillable().Optional(),
		field.Int32("reward_points").Comment("打赏积分").Nillable().Optional(),
		field.Int64("reward_setup_points").Comment("发布打赏区文章时的启用积分费用快照").Nillable().Optional(),
		field.Enum("publish_status").Values(contentenum.ArticlePublishStatusMap.EnumValues()...).Default(contentenum.ArticlePublishStatusDraft.String()).Comment("发布状态"),
		field.Enum("visibility").Values(contentenum.ArticleVisibilityMap.EnumValues()...).Default(contentenum.ArticleVisibilityPublic.String()).Comment("可见范围"),
		field.Enum("restriction").Values(contentenum.ContentRestrictionMap.EnumValues()...).Default(contentenum.ContentRestrictionNone.String()).Comment("治理限制"),
		field.Enum("type").Values(contentenum.ArticleTypeMap.EnumValues()...).Default(contentenum.ArticleTypeNormal.String()).Comment("文章类型"),
		field.String("statement").Comment("创作声明").Nillable().Optional(),
		field.Bool("commentable").Comment("是否允许评论").Default(true),
		field.Int64("pinned_comment_id").Comment("作者手动置顶的评论 ID").Nillable().Optional(),
		field.Bool("is_pinned").Comment("当前是否处于有效文章置顶状态").Default(false),
		field.Int32("pin_rank").Comment("当前文章置顶排序值").Default(0),
		field.Time("pin_started_at").Comment("当前有效文章置顶开始时间").Nillable().Optional(),
		field.Time("published_at").Comment("发布时间").Nillable().Optional(),
		field.String("published_city").Comment("发布时城市快照").MaxLen(128).Nillable().Optional(),
		field.Time("edited_at").Comment("内容编辑时间").Nillable().Optional(),
		field.Int32("view_count").Comment("浏览数").Default(0),
		field.Int32("thank_count").Comment("感谢数").Default(0),
		field.Int32("like_count").Comment("点赞数").Default(0),
		field.Int32("collect_count").Comment("收藏数").Default(0),
		field.Int32("watch_count").Comment("关注数").Default(0),
		field.Int32("reward_count").Comment("打赏数").Default(0),
		field.Int32("reply_count").Comment("回复数").Default(0),
		field.Int64("created_by").Comment("创建人 ID").Nillable().Optional(),
		field.Int64("updated_by").Comment("更新人 ID").Nillable().Optional(),
	}
}

func (Article) Mixin() []ent.Mixin {
	return []ent.Mixin{
		utilent.TimeAuditMixin{},
		utilent.SoftDeleteMixin{},
	}
}

func (Article) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("publish_status", "visibility", "restriction", "is_pinned", "pin_rank", "pin_started_at", "created_at", "id").
			Annotations(
				entsql.IndexWhere("deleted_at IS NULL"),
				entsql.DescColumns("restriction", "is_pinned", "pin_rank", "pin_started_at", "created_at"),
			),
		index.Fields("created_by", "publish_status", "visibility", "restriction", "is_pinned", "pin_rank", "pin_started_at", "created_at", "id").
			Annotations(
				entsql.IndexWhere("deleted_at IS NULL"),
				entsql.DescColumns("restriction", "is_pinned", "pin_rank", "pin_started_at", "created_at"),
			),
	}
}

func (Article) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("postscripts", ArticlePostscript.Type),
		edge.To("comments", Comment.Type),
		edge.To("tags", Tag.Type).
			StorageKey(edge.Table(constant.TablePrefixContent.String() + "article_tags")),
		edge.To("action_records", ArticleActionRecord.Type),
		edge.To("view_records", ArticleViewRecord.Type),
	}
}
