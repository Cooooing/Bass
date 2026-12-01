package repository

import (
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"time"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	utilent "common/pkg/util/ent"

	"content/internal/biz/model"
	"content/internal/data/gen"
	articleent "content/internal/data/gen/article"
	tagent "content/internal/data/gen/tag"
	"content/internal/enum"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
)

var _ contractrepository.ArticleRepo = (*ArticleRepo)(nil)

type ArticleRepo struct {
	db *gen.Client
}

func NewArticleRepo(
	db *gen.Client,
) contractrepository.ArticleRepo {
	return &ArticleRepo{
		db: db,
	}
}

func (r *ArticleRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *ArticleRepo) Save(ctx context.Context, article *model.Article) (*model.Article, error) {
	save, err := r.getClient(ctx).Article.Create().
		SetTitle(article.Title).
		SetContent(article.Content).
		SetNillableRewardContent(article.RewardContent).
		SetNillableRewardPoints(article.RewardPoints).
		SetPublishStatus(articleent.PublishStatus(article.PublishStatus)).
		SetVisibility(articleent.Visibility(article.Visibility)).
		SetRestriction(articleent.Restriction(article.Restriction)).
		SetType(articleent.Type(article.Type)).
		SetNillableStatement(article.Statement).
		SetCommentable(article.Commentable).
		SetNillablePinnedCommentID(article.PinnedID).
		SetNillablePublishedAt(article.PublishedAt).
		SetNillableEditedAt(article.EditedAt).
		SetNillableCreatedBy(article.CreatedBy).
		SetNillableUpdatedBy(article.UpdatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Article{
		ID:            save.ID,
		Title:         save.Title,
		Content:       save.Content,
		HasPostscript: save.HasPostscript,
		RewardContent: save.RewardContent,
		RewardPoints:  save.RewardPoints,
		PublishStatus: enum.ArticlePublishStatus(save.PublishStatus),
		Visibility:    enum.ArticleVisibility(save.Visibility),
		Restriction:   enum.ContentRestriction(save.Restriction),
		Type:          enum.ArticleType(save.Type),
		Statement:     save.Statement,
		Commentable:   save.Commentable,
		PinnedID:      save.PinnedCommentID,
		IsPinned:      save.IsPinned,
		PinRank:       save.PinRank,
		PinStartedAt:  save.PinStartedAt,
		PublishedAt:   save.PublishedAt,
		PublishedCity: save.PublishedCity,
		EditedAt:      save.EditedAt,
		ViewCount:     save.ViewCount,
		ThankCount:    save.ThankCount,
		LikeCount:     save.LikeCount,
		CollectCount:  save.CollectCount,
		WatchCount:    save.WatchCount,
		RewardCount:   save.RewardCount,
		ReplyCount:    save.ReplyCount,
		CreatedAt:     save.CreatedAt,
		UpdatedAt:     save.UpdatedAt,
		CreatedBy:     save.CreatedBy,
		UpdatedBy:     save.UpdatedBy,
		DeletedAt:     save.DeletedAt,
	}, nil
}

func (r *ArticleRepo) Update(ctx context.Context, article *model.Article) (*model.Article, error) {
	updateArticle := article
	save, err := r.getClient(ctx).Article.UpdateOneID(updateArticle.ID).
		SetTitle(updateArticle.Title).
		SetContent(updateArticle.Content).
		SetNillableRewardContent(updateArticle.RewardContent).
		SetNillableRewardPoints(updateArticle.RewardPoints).
		SetPublishStatus(articleent.PublishStatus(updateArticle.PublishStatus)).
		SetVisibility(articleent.Visibility(updateArticle.Visibility)).
		SetRestriction(articleent.Restriction(updateArticle.Restriction)).
		SetType(articleent.Type(updateArticle.Type)).
		SetNillableStatement(updateArticle.Statement).
		SetCommentable(updateArticle.Commentable).
		SetNillablePinnedCommentID(updateArticle.PinnedID).
		SetNillablePublishedAt(updateArticle.PublishedAt).
		SetNillableEditedAt(updateArticle.EditedAt).
		SetNillableUpdatedBy(updateArticle.UpdatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Article{
		ID:            save.ID,
		Title:         save.Title,
		Content:       save.Content,
		HasPostscript: save.HasPostscript,
		RewardContent: save.RewardContent,
		RewardPoints:  save.RewardPoints,
		PublishStatus: enum.ArticlePublishStatus(save.PublishStatus),
		Visibility:    enum.ArticleVisibility(save.Visibility),
		Restriction:   enum.ContentRestriction(save.Restriction),
		Type:          enum.ArticleType(save.Type),
		Statement:     save.Statement,
		Commentable:   save.Commentable,
		PinnedID:      save.PinnedCommentID,
		IsPinned:      save.IsPinned,
		PinRank:       save.PinRank,
		PinStartedAt:  save.PinStartedAt,
		PublishedAt:   save.PublishedAt,
		PublishedCity: save.PublishedCity,
		EditedAt:      save.EditedAt,
		ViewCount:     save.ViewCount,
		ThankCount:    save.ThankCount,
		LikeCount:     save.LikeCount,
		CollectCount:  save.CollectCount,
		RewardCount:   save.RewardCount,
		ReplyCount:    save.ReplyCount,
		CreatedAt:     save.CreatedAt,
		UpdatedAt:     save.UpdatedAt,
		CreatedBy:     save.CreatedBy,
		UpdatedBy:     save.UpdatedBy,
		DeletedAt:     save.DeletedAt,
	}, nil
}

func (r *ArticleRepo) UpdatePublishStatus(ctx context.Context, req *contractrepository.ArticleUpdatePublishStatusReq) error {
	articleID := req.ArticleID
	_, err := r.getClient(ctx).Article.Get(ctx, articleID)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return err
	}
	update := r.getClient(ctx).Article.UpdateOneID(articleID).
		SetPublishStatus(articleent.PublishStatus(req.PublishStatus)).
		SetVisibility(articleent.Visibility(req.Visibility))
	if req.PublishedAt != nil {
		update.SetPublishedAt(*req.PublishedAt)
	}
	if req.ClearPublished {
		update.ClearPublishedAt()
	}
	if req.PublishedCity != nil {
		update.SetPublishedCity(*req.PublishedCity)
	}
	if req.ClearPublishedCity {
		update.ClearPublishedCity()
	}
	if req.UpdatedBy != nil {
		update.SetUpdatedBy(*req.UpdatedBy)
	}
	return update.Exec(ctx)
}
func (r *ArticleRepo) UpdateVisibility(ctx context.Context, req *contractrepository.ArticleUpdateVisibilityReq) error {
	return r.getClient(ctx).Article.UpdateOneID(req.ArticleID).
		SetVisibility(articleent.Visibility(req.Visibility)).
		SetUpdatedBy(req.UpdatedBy).
		Exec(ctx)
}

func (r *ArticleRepo) UpdateRestriction(ctx context.Context, req *contractrepository.ArticleUpdateRestrictionReq) error {
	_, err := r.getClient(ctx).Article.Get(ctx, req.ArticleID)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return err
	}
	return r.getClient(ctx).Article.UpdateOneID(req.ArticleID).
		SetRestriction(articleent.Restriction(req.Restriction)).
		SetUpdatedBy(req.UpdatedBy).
		Exec(ctx)
}

func (r *ArticleRepo) DiscardDraft(ctx context.Context, articleID int64) error {
	return r.getClient(ctx).Article.DeleteOneID(articleID).Exec(ctx)
}

func (r *ArticleRepo) UpdateHasPostscript(ctx context.Context, req *contractrepository.ArticleUpdateHasPostscriptReq) error {
	return r.getClient(ctx).Article.UpdateOneID(req.ArticleID).
		SetHasPostscript(req.HasPostscript).
		SetUpdatedBy(req.UpdatedBy).
		Exec(ctx)
}

func (r *ArticleRepo) TryPublish(ctx context.Context, req *contractrepository.ArticleTryPublishReq) error {
	row, err := r.getClient(ctx).Article.Query().Where(articleent.IDEQ(req.ArticleID)).Only(ctx)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return err
	}
	if row.PublishStatus == articleent.PublishStatus(enum.ArticlePublishStatusPending) {
		return nil
	}
	if row.PublishStatus != articleent.PublishStatus(enum.ArticlePublishStatusDraft) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	count, err := r.getClient(ctx).Article.Update().
		Where(articleent.IDEQ(req.ArticleID), articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusDraft))).
		SetPublishStatus(articleent.PublishStatus(enum.ArticlePublishStatusPending)).
		SetNillableRewardSetupPoints(req.RewardSetupPoints).
		Save(ctx)
	if err != nil {
		return err
	}
	if count != 1 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	return nil
}

func (r *ArticleRepo) ConfirmPublish(ctx context.Context, req *contractrepository.ArticleConfirmPublishReq) error {
	update := r.getClient(ctx).Article.Update().
		Where(articleent.IDEQ(req.ArticleID), articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusPending))).
		SetPublishStatus(articleent.PublishStatus(enum.ArticlePublishStatusPublished)).
		SetPublishedAt(req.PublishedAt).
		SetNillableUpdatedBy(req.UpdatedBy)
	if req.PublishedCity == nil {
		update.ClearPublishedCity()
	} else {
		update.SetPublishedCity(*req.PublishedCity)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if count != 1 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	return nil
}

func (r *ArticleRepo) CancelPublish(ctx context.Context, articleID int64) error {
	err := r.getClient(ctx).Article.Update().
		Where(articleent.IDEQ(articleID), articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusPending))).
		SetPublishStatus(articleent.PublishStatus(enum.ArticlePublishStatusDraft)).
		Exec(ctx)
	return err
}

func (r *ArticleRepo) UpdatePinnedComment(ctx context.Context, req *contractrepository.ArticleUpdatePinnedCommentReq) error {
	update := r.getClient(ctx).Article.UpdateOneID(req.ArticleID).SetUpdatedBy(req.UpdatedBy)
	if req.PinnedID == nil {
		update.ClearPinnedCommentID()
	} else {
		update.SetPinnedCommentID(*req.PinnedID)
	}
	return update.Exec(ctx)
}

func (r *ArticleRepo) UpdatePinProjection(ctx context.Context, req *contractrepository.ArticleUpdatePinProjectionReq) error {
	if req == nil || req.ExpectedUpdatedAt == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	if req.IsPinned && req.PinStartedAt == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	update := r.getClient(ctx).Article.Update().
		Where(
			articleent.IDEQ(req.ArticleID),
			articleent.DeletedAtIsNil(),
			articleent.IsPinnedEQ(req.ExpectedIsPinned),
			articleent.PinRankEQ(req.ExpectedPinRank),
			articleent.UpdatedAtEQ(*req.ExpectedUpdatedAt),
		).
		SetIsPinned(req.IsPinned).
		SetPinRank(req.PinRank).
		SetUpdatedBy(req.UpdatedBy)
	if req.PinStartedAt != nil {
		update.SetPinStartedAt(*req.PinStartedAt)
	} else {
		update.ClearPinStartedAt()
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if updated != 1 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	return nil
}

func (r *ArticleRepo) AddStats(ctx context.Context, req *contractrepository.ArticleAddStatsReq) error {
	articleID := req.ArticleID
	stats := req.Stats
	update := r.getClient(ctx).Article.Update().Where(articleent.IDEQ(articleID))
	if stats.ViewCount != 0 {
		update.AddViewCount(stats.ViewCount)
	}
	if stats.ThankCount != 0 {
		update.AddThankCount(stats.ThankCount)
	}
	if stats.LikeCount != 0 {
		update.AddLikeCount(stats.LikeCount)
	}
	if stats.CollectCount != 0 {
		update.AddCollectCount(stats.CollectCount)
	}
	if stats.WatchCount != 0 {
		update.AddWatchCount(stats.WatchCount)
	}
	if stats.RewardCount != 0 {
		update.AddRewardCount(stats.RewardCount)
	}
	if stats.ReplyCount != 0 {
		update.AddReplyCount(stats.ReplyCount)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if count != 1 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	return nil
}

func (r *ArticleRepo) ReplaceTags(ctx context.Context, req *contractrepository.ArticleReplaceTagsReq) error {
	articleID := req.ArticleID
	tagIDs := req.TagIDs
	update := r.getClient(ctx).Article.UpdateOneID(articleID).ClearTags()
	if len(tagIDs) > 0 {
		update.AddTagIDs(tagIDs...)
	}
	if err := update.Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *ArticleRepo) BindTags(ctx context.Context, req *contractrepository.ArticleTagBindReq) ([]int64, error) {
	article, err := r.getClient(ctx).Article.Get(ctx, req.ArticleID)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	currentIDs, err := article.QueryTags().IDs(ctx)
	if err != nil {
		return nil, err
	}
	bindIDs, _ := lo.Difference(lo.Uniq(req.TagIDs), currentIDs)
	if len(bindIDs) == 0 {
		return []int64{}, nil
	}
	if err = r.getClient(ctx).Article.UpdateOneID(req.ArticleID).AddTagIDs(bindIDs...).Exec(ctx); err != nil {
		return nil, err
	}
	return bindIDs, nil
}

func (r *ArticleRepo) UnbindTags(ctx context.Context, req *contractrepository.ArticleTagBindReq) ([]int64, error) {
	article, err := r.getClient(ctx).Article.Get(ctx, req.ArticleID)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	currentIDs, err := article.QueryTags().IDs(ctx)
	if err != nil {
		return nil, err
	}
	removeIDs := lo.Intersect(lo.Uniq(req.TagIDs), currentIDs)
	if len(removeIDs) == 0 {
		return []int64{}, nil
	}
	if err = r.getClient(ctx).Article.UpdateOneID(req.ArticleID).RemoveTagIDs(removeIDs...).Exec(ctx); err != nil {
		return nil, err
	}
	return removeIDs, nil
}

func (r *ArticleRepo) ListTags(ctx context.Context, articleID int64) ([]*model.Tag, error) {
	article, err := r.getClient(ctx).Article.Get(ctx, articleID)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	tags, err := article.QueryTags().
		Where(tagent.DeletedAtIsNil()).
		Order(gen.Asc(tagent.FieldSort), gen.Asc(tagent.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(tags, func(item *gen.Tag, _ int) *model.Tag {
		return &model.Tag{
			ID:           item.ID,
			Code:         item.Code,
			Name:         item.Name,
			Description:  item.Description,
			DomainID:     item.DomainID,
			Icon:         item.Icon,
			Sort:         item.Sort,
			ArticleCount: item.ArticleCount,
			Status:       enum.TagStatus(item.Status),
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
		}
	}), nil
}

func (r *ArticleRepo) MapTags(ctx context.Context, req *contractrepository.ArticleMapTagsReq) (map[int64][]*model.Tag, error) {
	result := map[int64][]*model.Tag{}
	if req == nil || len(req.ArticleIDs) == 0 {
		return result, nil
	}
	query := r.getClient(ctx).Article.Query().
		Where(articleent.IDIn(lo.Uniq(req.ArticleIDs)...), articleent.DeletedAtIsNil()).
		WithTags(func(query *gen.TagQuery) {
			query.Where(tagent.DeletedAtIsNil())
			if req.Status != nil {
				query.Where(tagent.StatusEQ(tagent.Status(*req.Status)))
			}
			query.Order(gen.Asc(tagent.FieldSort), gen.Asc(tagent.FieldID))
		})
	articles, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	for _, article := range articles {
		tags := make([]*model.Tag, 0, len(article.Edges.Tags))
		for _, item := range article.Edges.Tags {
			tags = append(tags, &model.Tag{
				ID:           item.ID,
				Code:         item.Code,
				Name:         item.Name,
				Description:  item.Description,
				DomainID:     item.DomainID,
				Icon:         item.Icon,
				Sort:         item.Sort,
				ArticleCount: item.ArticleCount,
				Status:       enum.TagStatus(item.Status),
				CreatedAt:    item.CreatedAt,
				UpdatedAt:    item.UpdatedAt,
				CreatedBy:    item.CreatedBy,
				UpdatedBy:    item.UpdatedBy,
			})
		}
		result[article.ID] = tags
	}
	return result, nil
}

func (r *ArticleRepo) Exist(ctx context.Context, req *contractrepository.ArticleGetReq) (bool, error) {
	query := r.getClient(ctx).Article.Query()
	query = r.getQuery(query, req)
	exist, err := query.Exist(ctx)
	if err != nil {
		return false, err
	}
	return exist, nil
}

func (r *ArticleRepo) Get(ctx context.Context, req *contractrepository.ArticleGetReq) (*model.Article, error) {
	query := r.getClient(ctx).Article.Query()
	query = r.getQuery(query, req)
	a, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	return &model.Article{
		ID:            a.ID,
		Title:         a.Title,
		Content:       a.Content,
		HasPostscript: a.HasPostscript,
		RewardContent: a.RewardContent,
		RewardPoints:  a.RewardPoints,
		PublishStatus: enum.ArticlePublishStatus(a.PublishStatus),
		Visibility:    enum.ArticleVisibility(a.Visibility),
		Restriction:   enum.ContentRestriction(a.Restriction),
		Type:          enum.ArticleType(a.Type),
		Statement:     a.Statement,
		Commentable:   a.Commentable,
		PinnedID:      a.PinnedCommentID,
		IsPinned:      a.IsPinned,
		PinRank:       a.PinRank,
		PinStartedAt:  a.PinStartedAt,
		PublishedAt:   a.PublishedAt,
		PublishedCity: a.PublishedCity,
		EditedAt:      a.EditedAt,
		ViewCount:     a.ViewCount,
		ThankCount:    a.ThankCount,
		LikeCount:     a.LikeCount,
		CollectCount:  a.CollectCount,
		WatchCount:    a.WatchCount,
		RewardCount:   a.RewardCount,
		ReplyCount:    a.ReplyCount,
		CreatedAt:     a.CreatedAt,
		UpdatedAt:     a.UpdatedAt,
		CreatedBy:     a.CreatedBy,
		UpdatedBy:     a.UpdatedBy,
		DeletedAt:     a.DeletedAt,
	}, nil
}

func (r *ArticleRepo) List(ctx context.Context, req *contractrepository.ArticleGetReq) ([]*model.Article, error) {
	query := r.getClient(ctx).Article.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(list, func(item *gen.Article, _ int) *model.Article {
		return &model.Article{
			ID:            item.ID,
			Title:         item.Title,
			Content:       item.Content,
			HasPostscript: item.HasPostscript,
			RewardContent: item.RewardContent,
			RewardPoints:  item.RewardPoints,
			PublishStatus: enum.ArticlePublishStatus(item.PublishStatus),
			Visibility:    enum.ArticleVisibility(item.Visibility),
			Restriction:   enum.ContentRestriction(item.Restriction),
			Type:          enum.ArticleType(item.Type),
			Statement:     item.Statement,
			Commentable:   item.Commentable,
			PinnedID:      item.PinnedCommentID,
			IsPinned:      item.IsPinned,
			PinRank:       item.PinRank,
			PinStartedAt:  item.PinStartedAt,
			PublishedAt:   item.PublishedAt,
			PublishedCity: item.PublishedCity,
			EditedAt:      item.EditedAt,
			ViewCount:     item.ViewCount,
			ThankCount:    item.ThankCount,
			LikeCount:     item.LikeCount,
			CollectCount:  item.CollectCount,
			WatchCount:    item.WatchCount,
			RewardCount:   item.RewardCount,
			ReplyCount:    item.ReplyCount,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
			CreatedBy:     item.CreatedBy,
			UpdatedBy:     item.UpdatedBy,
			DeletedAt:     item.DeletedAt,
		}
	}), nil
}

func (r *ArticleRepo) Map(ctx context.Context, req *contractrepository.ArticleGetReq) (map[int64]*model.Article, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(list, func(item *model.Article) (int64, *model.Article) {
		return item.ID, item
	}), nil
}

func (r *ArticleRepo) Count(ctx context.Context, req *contractrepository.ArticleGetReq) (int, error) {
	query := r.getClient(ctx).Article.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *ArticleRepo) Page(ctx context.Context, req *contractrepository.ArticleGetReq, pageReq *commonmodel.PageReq) (*contractrepository.ArticlePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).Article.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	articles := lo.Map(list, func(item *gen.Article, _ int) *model.Article {
		return &model.Article{
			ID:            item.ID,
			Title:         item.Title,
			Content:       item.Content,
			HasPostscript: item.HasPostscript,
			RewardContent: item.RewardContent,
			RewardPoints:  item.RewardPoints,
			PublishStatus: enum.ArticlePublishStatus(item.PublishStatus),
			Visibility:    enum.ArticleVisibility(item.Visibility),
			Restriction:   enum.ContentRestriction(item.Restriction),
			Type:          enum.ArticleType(item.Type),
			Statement:     item.Statement,
			Commentable:   item.Commentable,
			PinnedID:      item.PinnedCommentID,
			IsPinned:      item.IsPinned,
			PinRank:       item.PinRank,
			PinStartedAt:  item.PinStartedAt,
			PublishedAt:   item.PublishedAt,
			PublishedCity: item.PublishedCity,
			EditedAt:      item.EditedAt,
			ViewCount:     item.ViewCount,
			ThankCount:    item.ThankCount,
			LikeCount:     item.LikeCount,
			CollectCount:  item.CollectCount,
			WatchCount:    item.WatchCount,
			RewardCount:   item.RewardCount,
			ReplyCount:    item.ReplyCount,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
			CreatedBy:     item.CreatedBy,
			UpdatedBy:     item.UpdatedBy,
			DeletedAt:     item.DeletedAt,
		}
	})
	return &contractrepository.ArticlePageResp{
		Rows: articles,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *ArticleRepo) getQuery(query *gen.ArticleQuery, req *contractrepository.ArticleGetReq) *gen.ArticleQuery {
	query = query.Where(articleent.DeletedAtIsNil())
	if req == nil {
		req = &contractrepository.ArticleGetReq{}
	}
	if req.Filter == nil || !req.Filter.SkipPinOrder {
		query = r.orderByEffectivePin(query)
	}
	query = r.applyArticleFilter(query, req.Filter)
	query = r.applyArticleScope(query, req.Scope)
	if req.Filter == nil || req.Filter.Order == nil {
		query = query.Order(gen.Desc(articleent.FieldCreatedAt))
	}
	return query.Order(gen.Desc(articleent.FieldID))
}

func (*ArticleRepo) orderByEffectivePin(query *gen.ArticleQuery) *gen.ArticleQuery {
	return query.Order(
		articleent.ByRestriction(sql.OrderDesc()),
		articleent.ByIsPinned(sql.OrderDesc()),
		articleent.ByPinRank(sql.OrderDesc()),
		articleent.ByPinStartedAt(sql.OrderDesc(), sql.OrderNullsLast()),
	)
}

func (r *ArticleRepo) applyArticleFilter(query *gen.ArticleQuery, filter *model.ArticleFilter) *gen.ArticleQuery {
	if filter == nil {
		return query
	}
	if filter.ArticleID != nil {
		query = query.Where(articleent.IDEQ(*filter.ArticleID))
	}
	if len(filter.ArticleIDs) > 0 {
		query = query.Where(articleent.IDIn(filter.ArticleIDs...))
	}
	if filter.TagID != nil {
		query = query.Where(articleent.HasTagsWith(tagent.IDEQ(*filter.TagID), tagent.DeletedAtIsNil()))
	}
	if filter.DomainID != nil {
		query = query.Where(articleent.HasTagsWith(tagent.DomainIDEQ(*filter.DomainID), tagent.DeletedAtIsNil()))
	}
	if filter.PublishStatus != nil {
		query = query.Where(articleent.PublishStatusEQ(articleent.PublishStatus(*filter.PublishStatus)))
	}
	if len(filter.PublishStatuses) > 0 {
		query = query.Where(articleent.PublishStatusIn(lo.Map(filter.PublishStatuses, func(item enum.ArticlePublishStatus, _ int) articleent.PublishStatus {
			return articleent.PublishStatus(item)
		})...))
	}
	if filter.Visibility != nil {
		query = query.Where(articleent.VisibilityEQ(articleent.Visibility(*filter.Visibility)))
	}
	if len(filter.Visibilities) > 0 {
		query = query.Where(articleent.VisibilityIn(lo.Map(filter.Visibilities, func(item enum.ArticleVisibility, _ int) articleent.Visibility {
			return articleent.Visibility(item)
		})...))
	}
	if filter.Restriction != nil {
		query = query.Where(articleent.RestrictionEQ(articleent.Restriction(*filter.Restriction)))
	}
	if len(filter.Restrictions) > 0 {
		query = query.Where(articleent.RestrictionIn(lo.Map(filter.Restrictions, func(item enum.ContentRestriction, _ int) articleent.Restriction {
			return articleent.Restriction(item)
		})...))
	}
	if filter.AuthorID != nil {
		query = query.Where(articleent.CreatedByEQ(*filter.AuthorID))
	}
	if len(filter.AuthorIDs) > 0 {
		query = query.Where(articleent.CreatedByIn(filter.AuthorIDs...))
	}
	if len(filter.ExcludedAuthorIDs) > 0 {
		query = query.Where(articleent.CreatedByNotIn(filter.ExcludedAuthorIDs...))
	}
	if filter.Type != nil {
		query = query.Where(articleent.TypeEQ(articleent.Type(*filter.Type)))
	}
	if filter.PublishedAtEnd != nil {
		query = query.Where(articleent.PublishedAtLTE(*filter.PublishedAtEnd))
	}
	if filter.PublishedCity != nil {
		query = query.Where(articleent.PublishedCityEQ(*filter.PublishedCity))
	}
	if filter.Scheduled != nil {
		query = query.Where(articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusDraft)))
		if *filter.Scheduled {
			query = query.Where(articleent.PublishedAtNotNil())
		} else {
			query = query.Where(articleent.PublishedAtIsNil())
		}
	}
	if filter.IsPinned != nil {
		query = query.Where(articleent.IsPinnedEQ(*filter.IsPinned))
	}
	if filter.Order != nil {
		switch *filter.Order {
		case enum.ArticleOrderNewest:
			query = query.Order(gen.Desc(articleent.FieldCreatedAt))
		case enum.ArticleOrderHottest:
			query = query.Where(articleent.CreatedAtGTE(time.Now().Add(-30 * 24 * time.Hour))).
				Order(func(s *sql.Selector) {
					s.OrderExpr(sql.Expr(`
        (
            (reply_count * 8 + like_count * 4 + collect_count * 6 + thank_count * 2 + reward_count * 3)
            /
            pow((extract(epoch from (now() - created_at)) / 3600) + 2 , 1.3)
        ) DESC`))
				})
		}
	}
	return query
}

func (r *ArticleRepo) applyArticleScope(query *gen.ArticleQuery, scope *model.ArticleScopeFilter) *gen.ArticleQuery {
	if scope == nil {
		return query
	}
	if scope.PublicVisibleOnly {
		return r.applyPublicArticleScope(query, scope)
	}
	if scope.PublishStatus != nil {
		query = query.Where(articleent.PublishStatusEQ(articleent.PublishStatus(*scope.PublishStatus)))
	}
	if len(scope.PublishStatuses) > 0 {
		query = query.Where(articleent.PublishStatusIn(lo.Map(scope.PublishStatuses, func(item enum.ArticlePublishStatus, _ int) articleent.PublishStatus {
			return articleent.PublishStatus(item)
		})...))
	}
	if scope.Visibility != nil {
		query = query.Where(articleent.VisibilityEQ(articleent.Visibility(*scope.Visibility)))
	}
	if len(scope.Visibilities) > 0 {
		query = query.Where(articleent.VisibilityIn(lo.Map(scope.Visibilities, func(item enum.ArticleVisibility, _ int) articleent.Visibility { return articleent.Visibility(item) })...))
	}
	if scope.Restriction != nil {
		query = query.Where(articleent.RestrictionEQ(articleent.Restriction(*scope.Restriction)))
	}
	if len(scope.Restrictions) > 0 {
		query = query.Where(articleent.RestrictionIn(lo.Map(scope.Restrictions, func(item enum.ContentRestriction, _ int) articleent.Restriction { return articleent.Restriction(item) })...))
	}
	if scope.AuthorID != nil {
		query = query.Where(articleent.CreatedByEQ(*scope.AuthorID))
	}
	return query
}

func (r *ArticleRepo) applyPublicArticleScope(query *gen.ArticleQuery, scope *model.ArticleScopeFilter) *gen.ArticleQuery {
	query = query.Where(
		articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusPublished)),
		articleent.VisibilityEQ(articleent.Visibility(enum.ArticleVisibilityPublic)),
		articleent.RestrictionIn(articleent.Restriction(enum.ContentRestrictionNone), articleent.Restriction(enum.ContentRestrictionLocked)),
	)
	if scope.AuthorID != nil {
		query = query.Where(articleent.CreatedByEQ(*scope.AuthorID))
	}
	return query
}
