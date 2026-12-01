package repository

import (
	"context"
	"math"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/biz/model"
	"content/internal/data/gen"
	"content/internal/data/gen/article"
	"content/internal/data/gen/articleactionrecord"
	"content/internal/data/gen/articleviewrecord"
	"content/internal/data/gen/comment"
	"content/internal/data/gen/commentactionrecord"
	"content/internal/enum"
)

var _ contractrepository.StatisticsRepo = (*StatisticsRepo)(nil)

// StatisticsRepo 以分组查询批量统计内容领域事实表。
type StatisticsRepo struct{ db *gen.Client }

// NewStatisticsRepo 创建内容统计仓储。
func NewStatisticsRepo(db *gen.Client) contractrepository.StatisticsRepo {
	return &StatisticsRepo{db: db}
}

// BatchCountUserBehaviors 以用户维度聚合所有内容行为，避免为每个账号重复查询。
func (r *StatisticsRepo) BatchCountUserBehaviors(ctx context.Context, req *contractrepository.BatchCountUserBehaviorsReq) ([]*model.UserBehaviorCount, error) {
	counts := make(map[int64]*model.UserBehaviorCount, len(req.UserIDs))
	for _, userID := range req.UserIDs {
		counts[userID] = &model.UserBehaviorCount{UserID: userID}
	}
	type row struct {
		UserID int64  `json:"user_id"`
		Count  int    `json:"count"`
		Type   string `json:"type"`
	}
	type creatorRow struct {
		UserID int64 `json:"created_by"`
		Count  int   `json:"count"`
	}
	var rows []row
	var creators []creatorRow
	if err := r.db.Article.Query().Where(article.CreatedByIn(req.UserIDs...), article.CreatedAtGTE(req.Start), article.CreatedAtLT(req.End), article.DeletedAtIsNil(), article.PublishStatusEQ(article.PublishStatus(enum.ArticlePublishStatusPublished))).GroupBy(article.FieldCreatedBy).Aggregate(gen.Count()).Scan(ctx, &creators); err != nil {
		return nil, err
	}
	for _, item := range creators {
		counts[item.UserID].ArticleCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
	}
	creators = nil
	if err := r.db.Comment.Query().Where(comment.CreatedByIn(req.UserIDs...), comment.CreatedAtGTE(req.Start), comment.CreatedAtLT(req.End), comment.DeletedAtIsNil()).GroupBy(comment.FieldCreatedBy).Aggregate(gen.Count()).Scan(ctx, &creators); err != nil {
		return nil, err
	}
	for _, item := range creators {
		counts[item.UserID].CommentCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
	}
	rows = nil
	articleStatuses := make([]articleactionrecord.Status, 0, len(req.Statuses))
	commentStatuses := make([]commentactionrecord.Status, 0, len(req.Statuses))
	for _, status := range req.Statuses {
		articleStatuses = append(articleStatuses, articleactionrecord.Status(status))
		commentStatuses = append(commentStatuses, commentactionrecord.Status(status))
	}
	if err := r.db.ArticleActionRecord.Query().Where(articleactionrecord.UserIDIn(req.UserIDs...), articleactionrecord.StatusIn(articleStatuses...), articleactionrecord.CreatedAtGTE(req.Start), articleactionrecord.CreatedAtLT(req.End)).GroupBy(articleactionrecord.FieldUserID, articleactionrecord.FieldType).Aggregate(gen.Count()).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, item := range rows {
		switch enum.ArticleAction(item.Type) {
		case enum.ArticleActionLike:
			counts[item.UserID].ArticleLikeCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
		case enum.ArticleActionThank:
			counts[item.UserID].ArticleThankCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
		case enum.ArticleActionReward:
			counts[item.UserID].ArticleRewardCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
		}
	}
	rows = nil
	if err := r.db.CommentActionRecord.Query().Where(commentactionrecord.UserIDIn(req.UserIDs...), commentactionrecord.StatusIn(commentStatuses...), commentactionrecord.CreatedAtGTE(req.Start), commentactionrecord.CreatedAtLT(req.End)).GroupBy(commentactionrecord.FieldUserID, commentactionrecord.FieldType).Aggregate(gen.Count()).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, item := range rows {
		switch enum.CommentAction(item.Type) {
		case enum.CommentActionLike:
			counts[item.UserID].CommentLikeCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
		case enum.CommentActionThank:
			counts[item.UserID].CommentThankCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
		}
	}
	rows = nil
	if err := r.db.ArticleViewRecord.Query().Where(articleviewrecord.UserIDIn(req.UserIDs...), articleviewrecord.ViewedAtGTE(req.Start), articleviewrecord.ViewedAtLT(req.End)).GroupBy(articleviewrecord.FieldUserID).Aggregate(gen.Count()).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, item := range rows {
		counts[item.UserID].ViewCount = int32(min(item.Count, math.MaxInt32)) // #nosec G115 -- count 已限制为 MaxInt32。
	}
	result := make([]*model.UserBehaviorCount, 0, len(req.UserIDs))
	for _, userID := range req.UserIDs {
		result = append(result, counts[userID])
	}
	return result, nil
}
