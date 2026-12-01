package repository

import (
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"database/sql/driver"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	utilent "common/pkg/util/ent"

	"content/internal/biz/model"
	"content/internal/data/gen"
	articleent "content/internal/data/gen/article"
	commentent "content/internal/data/gen/comment"
	"content/internal/enum"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
)

var _ contractrepository.CommentRepo = (*CommentRepo)(nil)

type CommentRepo struct {
	db *gen.Client
}

func NewCommentRepo(
	db *gen.Client,
) contractrepository.CommentRepo {
	return &CommentRepo{
		db: db,
	}
}

func (r *CommentRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *CommentRepo) Save(ctx context.Context, comment *model.Comment) (*model.Comment, error) {
	save, err := r.getClient(ctx).Comment.Create().
		SetArticleID(comment.ArticleID).
		SetContent(comment.Content).
		SetLevel(comment.Level).
		SetNillableParentID(comment.ParentID).
		SetNillableReplyID(comment.ReplyID).
		SetRestriction(commentent.Restriction(comment.Restriction)).
		SetNillableCreatedBy(comment.CreatedBy).
		SetNillableUpdatedBy(comment.UpdatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Comment{
		ID:          save.ID,
		ArticleID:   save.ArticleID,
		Content:     save.Content,
		Level:       save.Level,
		ParentID:    save.ParentID,
		ReplyID:     save.ReplyID,
		Restriction: enum.ContentRestriction(save.Restriction),
		ThankCount:  save.ThankCount,
		LikeCount:   save.LikeCount,
		ReplyCount:  save.ReplyCount,
		CreatedAt:   save.CreatedAt,
		UpdatedAt:   save.UpdatedAt,
		CreatedBy:   save.CreatedBy,
		UpdatedBy:   save.UpdatedBy,
		DeletedAt:   save.DeletedAt,
	}, nil
}

func (r *CommentRepo) UpdateRestriction(ctx context.Context, req *contractrepository.CommentUpdateRestrictionReq) error {
	commentID := req.CommentID
	restriction := req.Restriction
	updatedBy := req.UpdatedBy
	if err := r.getClient(ctx).Comment.UpdateOneID(commentID).
		SetRestriction(commentent.Restriction(restriction)).
		SetUpdatedBy(updatedBy).
		Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *CommentRepo) AddStats(ctx context.Context, req *contractrepository.CommentAddStatsReq) error {
	commentID := req.CommentID
	stats := req.Stats
	update := r.getClient(ctx).Comment.Update().Where(commentent.IDEQ(commentID))
	if stats.ThankCount != 0 {
		update.AddThankCount(stats.ThankCount)
	}
	if stats.LikeCount != 0 {
		update.AddLikeCount(stats.LikeCount)
	}
	if stats.ReplyCount != 0 {
		update.AddReplyCount(stats.ReplyCount)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if count != 1 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_COMMENT_NOT_FOUND)
	}
	return nil
}

func (r *CommentRepo) Exist(ctx context.Context, req *contractrepository.CommentGetReq) (bool, error) {
	query := r.getClient(ctx).Comment.Query()
	query = r.getQuery(query, req)
	exist, err := query.Exist(ctx)
	if err != nil {
		return false, err
	}
	return exist, nil
}

func (r *CommentRepo) Get(ctx context.Context, req *contractrepository.CommentGetReq) (*model.Comment, error) {
	query := r.getClient(ctx).Comment.Query()
	query = r.getQuery(query, req)
	c, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_COMMENT_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	return &model.Comment{
		ID:          c.ID,
		ArticleID:   c.ArticleID,
		Content:     c.Content,
		Level:       c.Level,
		ParentID:    c.ParentID,
		ReplyID:     c.ReplyID,
		Restriction: enum.ContentRestriction(c.Restriction),
		ThankCount:  c.ThankCount,
		LikeCount:   c.LikeCount,
		ReplyCount:  c.ReplyCount,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		CreatedBy:   c.CreatedBy,
		UpdatedBy:   c.UpdatedBy,
		DeletedAt:   c.DeletedAt,
	}, nil
}

func (r *CommentRepo) List(ctx context.Context, req *contractrepository.CommentGetReq) ([]*model.Comment, error) {
	query := r.getClient(ctx).Comment.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(list, func(item *gen.Comment, _ int) *model.Comment {
		return &model.Comment{
			ID:          item.ID,
			ArticleID:   item.ArticleID,
			Content:     item.Content,
			Level:       item.Level,
			ParentID:    item.ParentID,
			ReplyID:     item.ReplyID,
			Restriction: enum.ContentRestriction(item.Restriction),
			ThankCount:  item.ThankCount,
			LikeCount:   item.LikeCount,
			ReplyCount:  item.ReplyCount,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
			CreatedBy:   item.CreatedBy,
			UpdatedBy:   item.UpdatedBy,
			DeletedAt:   item.DeletedAt,
		}
	}), nil
}

func (r *CommentRepo) Map(ctx context.Context, req *contractrepository.CommentGetReq) (map[int64]*model.Comment, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(list, func(item *model.Comment) (int64, *model.Comment) {
		return item.ID, item
	}), nil
}

func (r *CommentRepo) Count(ctx context.Context, req *contractrepository.CommentGetReq) (int, error) {
	query := r.getClient(ctx).Comment.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CommentRepo) Page(ctx context.Context, req *contractrepository.CommentGetReq, pageReq *commonmodel.PageReq) (*contractrepository.CommentPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).Comment.Query().WithReply(func(q *gen.CommentQuery) {
		q.Where(commentent.DeletedAtIsNil())
	})
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	comments := lo.Map(list, func(item *gen.Comment, _ int) *model.Comment {
		out := &model.Comment{
			ID:          item.ID,
			ArticleID:   item.ArticleID,
			Content:     item.Content,
			Level:       item.Level,
			ParentID:    item.ParentID,
			ReplyID:     item.ReplyID,
			Restriction: enum.ContentRestriction(item.Restriction),
			ThankCount:  item.ThankCount,
			LikeCount:   item.LikeCount,
			ReplyCount:  item.ReplyCount,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
			CreatedBy:   item.CreatedBy,
			UpdatedBy:   item.UpdatedBy,
			DeletedAt:   item.DeletedAt,
		}
		if item.Edges.Reply != nil {
			out.ReplyUserID = item.Edges.Reply.CreatedBy
		}
		return out
	})
	return &contractrepository.CommentPageResp{
		Rows: comments,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *CommentRepo) ListReplyPreviews(ctx context.Context, req *contractrepository.CommentReplyPreviewReq) ([]*contractrepository.CommentReplyPreview, error) {
	parentIDs := lo.Uniq(req.ParentIDs)
	if len(parentIDs) == 0 {
		return nil, nil
	}
	limit := int(req.LimitPerParent)
	if limit <= 0 {
		limit = 3
	}
	if limit > 5 {
		limit = 5
	}
	replyMap := make(map[int64][]*model.Comment, len(parentIDs))
	for _, parentID := range parentIDs {
		query := r.getClient(ctx).Comment.Query().WithReply(func(q *gen.CommentQuery) {
			q.Where(commentent.DeletedAtIsNil())
		}).Limit(limit)
		filter := &model.CommentFilter{ParentID: new(parentID)}
		if req.Filter != nil {
			filter.ArticleID = req.Filter.ArticleID
			filter.Restriction = req.Filter.Restriction
			filter.Restrictions = req.Filter.Restrictions
			filter.Order = req.Filter.Order
		}
		query = r.getQuery(query, &contractrepository.CommentGetReq{
			Filter: filter,
			Scope:  req.Scope,
		})
		list, err := query.All(ctx)
		if err != nil {
			return nil, err
		}
		replyMap[parentID] = lo.Map(list, func(item *gen.Comment, _ int) *model.Comment {
			out := &model.Comment{
				ID:          item.ID,
				ArticleID:   item.ArticleID,
				Content:     item.Content,
				Level:       item.Level,
				ParentID:    item.ParentID,
				ReplyID:     item.ReplyID,
				Restriction: enum.ContentRestriction(item.Restriction),
				ThankCount:  item.ThankCount,
				LikeCount:   item.LikeCount,
				ReplyCount:  item.ReplyCount,
				CreatedAt:   item.CreatedAt,
				UpdatedAt:   item.UpdatedAt,
				CreatedBy:   item.CreatedBy,
				UpdatedBy:   item.UpdatedBy,
				DeletedAt:   item.DeletedAt,
			}
			if item.Edges.Reply != nil {
				out.ReplyUserID = item.Edges.Reply.CreatedBy
			}
			return out
		})
	}
	return lo.Map(parentIDs, func(parentID int64, _ int) *contractrepository.CommentReplyPreview {
		return &contractrepository.CommentReplyPreview{
			ParentID: parentID,
			Rows:     replyMap[parentID],
		}
	}), nil
}

func (r *CommentRepo) getQuery(query *gen.CommentQuery, req *contractrepository.CommentGetReq) *gen.CommentQuery {
	query = query.Where(commentent.DeletedAtIsNil())
	if req == nil {
		req = &contractrepository.CommentGetReq{}
	}
	query = r.applyCommentFilter(query, req.Filter)
	query = r.applyCommentScope(query, req.Scope)
	if req.Filter == nil || req.Filter.Order == nil {
		return query.Order(gen.Desc(commentent.FieldCreatedAt, commentent.FieldID))
	}
	return query
}

func (r *CommentRepo) applyCommentFilter(query *gen.CommentQuery, filter *model.CommentFilter) *gen.CommentQuery {
	if filter == nil {
		return query
	}
	if filter.ParentID != nil {
		query = query.Where(commentent.ParentIDEQ(*filter.ParentID))
	}
	if filter.ReplyID != nil {
		query = query.Where(commentent.ReplyIDEQ(*filter.ReplyID))
	}
	if filter.CommentID != nil {
		query = query.Where(commentent.IDEQ(*filter.CommentID))
	}
	if len(filter.CommentIDs) > 0 {
		query = query.Where(commentent.IDIn(filter.CommentIDs...))
	}
	if filter.ArticleID != nil {
		query = query.Where(commentent.ArticleIDEQ(*filter.ArticleID))
	}
	if len(filter.ArticleIDs) > 0 {
		query = query.Where(commentent.ArticleIDIn(filter.ArticleIDs...))
	}
	if filter.CreatedBy != nil {
		query = query.Where(commentent.CreatedByEQ(*filter.CreatedBy))
	}
	if len(filter.ExcludedUserIDs) > 0 {
		query = query.Where(commentent.CreatedByNotIn(filter.ExcludedUserIDs...))
	}
	if len(filter.ExcludedIDs) > 0 {
		query = query.Where(commentent.IDNotIn(filter.ExcludedIDs...))
	}
	if filter.Restriction != nil {
		query = query.Where(commentent.RestrictionEQ(commentent.Restriction(*filter.Restriction)))
	}
	if len(filter.Restrictions) > 0 {
		query = query.Where(commentent.RestrictionIn(lo.Map(filter.Restrictions, func(item enum.ContentRestriction, _ int) commentent.Restriction {
			return commentent.Restriction(item)
		})...))
	}
	if filter.Level != nil {
		query = query.Where(commentent.LevelEQ(*filter.Level))
	}
	if filter.Order != nil {
		switch *filter.Order {
		case enum.CommentOrderNewest:
			query = query.Order(gen.Desc(commentent.FieldCreatedAt, commentent.FieldID))
		case enum.CommentOrderOldest:
			query = query.Order(gen.Asc(commentent.FieldCreatedAt, commentent.FieldID))
		case enum.CommentOrderHottest:
			query = query.
				Order(func(s *sql.Selector) {
					s.OrderExpr(sql.Expr(`
        (
            (reply_count * 6 + like_count * 4 + thank_count * 2)
            /
            pow((extract(epoch from (now() - created_at)) / 3600) + 1.5, 1.8)
        ) DESC`))
				}, gen.Desc(commentent.FieldID))
		}
	}
	return query
}

func (r *CommentRepo) applyCommentScope(query *gen.CommentQuery, scope *model.CommentScopeFilter) *gen.CommentQuery {
	if scope == nil {
		return query
	}
	if scope.CreatedBy != nil {
		query = query.Where(commentent.CreatedByEQ(*scope.CreatedBy))
	}
	if scope.Restriction != nil {
		query = query.Where(commentent.RestrictionEQ(commentent.Restriction(*scope.Restriction)))
	}
	if len(scope.Restrictions) > 0 {
		query = query.Where(commentent.RestrictionIn(lo.Map(scope.Restrictions, func(item enum.ContentRestriction, _ int) commentent.Restriction { return commentent.Restriction(item) })...))
	}
	if scope.ArticlePublicVisible {
		query = query.Where(commentent.HasArticleWith(
			articleent.DeletedAtIsNil(),
			articleent.PublishStatusIn(articleent.PublishStatusPublished, articleent.PublishStatusArchived),
			articleent.VisibilityEQ(articleent.VisibilityPublic),
			articleent.RestrictionIn(articleent.RestrictionNone, articleent.RestrictionLocked),
		))
	}
	return query
}

func (r *CommentRepo) GetArticleLastComment(ctx context.Context, req *contractrepository.CommentGetReq) (*model.Comment, error) {
	if req.Filter.ArticleID == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	query := r.getClient(ctx).Comment.Query()
	query = r.getQuery(query, req)
	c, err := query.Order(gen.Desc(commentent.FieldCreatedAt)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.Comment{
		ID:          c.ID,
		ArticleID:   c.ArticleID,
		Content:     c.Content,
		Level:       c.Level,
		ParentID:    c.ParentID,
		ReplyID:     c.ReplyID,
		Restriction: enum.ContentRestriction(c.Restriction),
		ThankCount:  c.ThankCount,
		LikeCount:   c.LikeCount,
		ReplyCount:  c.ReplyCount,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		CreatedBy:   c.CreatedBy,
		UpdatedBy:   c.UpdatedBy,
		DeletedAt:   c.DeletedAt,
	}, nil
}

func (r *CommentRepo) MapArticleLastComments(ctx context.Context, req *contractrepository.CommentGetReq) (map[int64]*model.Comment, error) {
	if len(req.Filter.ArticleIDs) == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	articleIDValues := lo.Map(req.Filter.ArticleIDs, func(item int64, _ int) driver.Value {
		return item
	})
	commentTable := sql.Table(commentent.Table)
	query := r.getClient(ctx).Comment.Query().
		Where(func(s *sql.Selector) {
			sub := sql.Select(
				commentTable.C(commentent.FieldArticleID),
				sql.As(sql.Max(commentTable.C(commentent.FieldCreatedAt)), "latest_time"),
			).
				From(commentTable).
				Where(sql.InValues(commentTable.C(commentent.FieldArticleID), articleIDValues...)).
				Where(sql.IsNull(commentTable.C(commentent.FieldDeletedAt))).
				GroupBy(commentTable.C(commentent.FieldArticleID))
			if req.Filter.Restriction != nil {
				sub = sub.Where(sql.EQ(commentTable.C(commentent.FieldRestriction), string(commentent.Restriction(*req.Filter.Restriction))))
			}
			if len(req.Filter.Restrictions) > 0 {
				restrictionValues := lo.Map(req.Filter.Restrictions, func(item enum.ContentRestriction, _ int) driver.Value {
					return string(commentent.Restriction(item))
				})
				sub = sub.Where(sql.InValues(commentTable.C(commentent.FieldRestriction), restrictionValues...))
			}
			s.Join(sub).On(
				s.C(commentent.FieldArticleID), sub.C(commentent.FieldArticleID),
			).On(
				s.C(commentent.FieldCreatedAt), sub.C("latest_time"),
			)
		}).
		Where(commentent.ArticleIDIn(req.Filter.ArticleIDs...), commentent.DeletedAtIsNil())
	if req.Filter.Restriction != nil {
		query = query.Where(commentent.RestrictionEQ(commentent.Restriction(*req.Filter.Restriction)))
	}
	if len(req.Filter.ExcludedUserIDs) > 0 {
		query = query.Where(commentent.CreatedByNotIn(req.Filter.ExcludedUserIDs...))
	}
	if len(req.Filter.Restrictions) > 0 {
		query = query.Where(commentent.RestrictionIn(lo.Map(req.Filter.Restrictions, func(item enum.ContentRestriction, _ int) commentent.Restriction {
			return commentent.Restriction(item)
		})...))
	}
	comments, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(comments, func(item *gen.Comment) (int64, *model.Comment) {
		return item.ArticleID, &model.Comment{
			ID:          item.ID,
			ArticleID:   item.ArticleID,
			Content:     item.Content,
			Level:       item.Level,
			ParentID:    item.ParentID,
			ReplyID:     item.ReplyID,
			Restriction: enum.ContentRestriction(item.Restriction),
			ThankCount:  item.ThankCount,
			LikeCount:   item.LikeCount,
			ReplyCount:  item.ReplyCount,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
			CreatedBy:   item.CreatedBy,
			UpdatedBy:   item.UpdatedBy,
			DeletedAt:   item.DeletedAt,
		}
	}), nil
}
