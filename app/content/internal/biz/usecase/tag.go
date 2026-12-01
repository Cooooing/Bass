package usecase

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"

	"content/internal/biz/model"
	"content/internal/enum"

	"github.com/samber/lo"
)

type TagUsecase struct {
	tx          utilent.TxFunc
	tagRepo     contractrepository.TagRepo
	articleRepo contractrepository.ArticleRepo
}

func NewTagUsecase(
	tx utilent.TxFunc,
	tagRepo contractrepository.TagRepo,
	articleRepo contractrepository.ArticleRepo,
) *TagUsecase {
	return &TagUsecase{
		tx:          tx,
		tagRepo:     tagRepo,
		articleRepo: articleRepo,
	}
}

func (t *TagUsecase) Saves(ctx context.Context, tags []*model.Tag) ([]*model.Tag, error) {
	var (
		rows []*model.Tag
		err  error
	)
	err = t.tx(ctx, func(ctx context.Context) error {
		rows, err = t.tagRepo.Saves(ctx, tags)
		return err
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (t *TagUsecase) Update(ctx context.Context, tag *model.Tag) (*model.Tag, error) {
	var (
		updated *model.Tag
		err     error
	)
	err = t.tx(ctx, func(ctx context.Context) error {
		updated, err = t.tagRepo.Update(ctx, tag)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

type TagPageReq struct {
	Page        *commonmodel.PageReq
	TagIDs      []int64
	Code        *string
	Name        *string
	Names       []string
	Description *string
	Status      *enum.TagStatus
	DomainID    *int64
}

type TagPageResp struct {
	Rows []*model.Tag
	Page *commonmodel.PageResp
}

func (t *TagUsecase) Page(ctx context.Context, req *TagPageReq) (*TagPageResp, error) {
	if req == nil {
		req = &TagPageReq{}
	}
	pageResp, err := t.tagRepo.Page(ctx, &contractrepository.TagGetReq{
		Page:        req.Page,
		TagIDs:      req.TagIDs,
		Code:        req.Code,
		Name:        req.Name,
		Names:       req.Names,
		Description: req.Description,
		Status:      req.Status,
		DomainID:    req.DomainID,
	})
	if err != nil {
		return nil, err
	}
	return &TagPageResp{
		Rows: pageResp.Rows,
		Page: pageResp.Page,
	}, nil
}

type ArticleTagReq struct {
	ArticleID int64
	TagIDs    []int64
	UserID    int64
	Manager   bool
}

func (t *TagUsecase) BindArticle(ctx context.Context, req *ArticleTagReq) error {
	tagIDs := lo.Uniq(req.TagIDs)
	err := t.tx(ctx, func(ctx context.Context) error {
		article, err := t.articleRepo.Get(ctx, &contractrepository.ArticleGetReq{
			Filter: &model.ArticleFilter{ArticleID: &req.ArticleID},
		})
		if err != nil {
			return err
		}
		if !req.Manager {
			if article.CreatedBy == nil || *article.CreatedBy != req.UserID {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
			}
			if article.PublishStatus != enum.ArticlePublishStatusDraft {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
			}
		}
		count, err := t.tagRepo.Count(ctx, &contractrepository.TagGetReq{
			TagIDs: tagIDs,
			Status: new(enum.TagStatusEnabled),
		})
		if err != nil {
			return err
		}
		if count != len(tagIDs) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_NOT_FOUND)
		}
		currentTags, err := t.articleRepo.ListTags(ctx, req.ArticleID)
		if err != nil {
			return err
		}
		currentTagIDs := lo.Map(currentTags, func(item *model.Tag, _ int) int64 {
			return item.ID
		})
		bindIDs, _ := lo.Difference(tagIDs, currentTagIDs)
		if len(currentTagIDs)+len(bindIDs) > 5 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
		}
		actualBindIDs, err := t.articleRepo.BindTags(ctx, &contractrepository.ArticleTagBindReq{
			ArticleID: req.ArticleID,
			TagIDs:    tagIDs,
		})
		if err != nil {
			return err
		}
		return t.tagRepo.AddArticleCount(ctx, &contractrepository.TagAddArticleCountReq{
			TagIDs: actualBindIDs,
			Delta:  1,
		})
	})
	if err != nil {
		return err
	}
	return nil
}

func (t *TagUsecase) UnbindArticle(ctx context.Context, req *ArticleTagReq) error {
	tagIDs := lo.Uniq(req.TagIDs)
	err := t.tx(ctx, func(ctx context.Context) error {
		article, err := t.articleRepo.Get(ctx, &contractrepository.ArticleGetReq{
			Filter: &model.ArticleFilter{ArticleID: &req.ArticleID},
		})
		if err != nil {
			return err
		}
		if !req.Manager {
			if article.CreatedBy == nil || *article.CreatedBy != req.UserID {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
			}
			if article.PublishStatus != enum.ArticlePublishStatusDraft {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
			}
		}
		actualUnbindIDs, err := t.articleRepo.UnbindTags(ctx, &contractrepository.ArticleTagBindReq{
			ArticleID: req.ArticleID,
			TagIDs:    tagIDs,
		})
		if err != nil {
			return err
		}
		return t.tagRepo.AddArticleCount(ctx, &contractrepository.TagAddArticleCountReq{
			TagIDs: actualUnbindIDs,
			Delta:  -1,
		})
	})
	if err != nil {
		return err
	}
	return nil
}

func (t *TagUsecase) ListArticleTags(ctx context.Context, articleID int64) ([]*model.Tag, error) {
	rows, err := t.articleRepo.ListTags(ctx, articleID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (t *TagUsecase) Map(ctx context.Context, tagIDs []int64, status *enum.TagStatus) (map[int64]*model.Tag, error) {
	if len(tagIDs) == 0 {
		return map[int64]*model.Tag{}, nil
	}
	return t.tagRepo.Map(ctx, &contractrepository.TagGetReq{TagIDs: tagIDs, Status: status})
}

func (t *TagUsecase) MapArticleTags(ctx context.Context, articleIDs []int64, status *enum.TagStatus) (map[int64][]*model.Tag, error) {
	return t.articleRepo.MapTags(ctx, &contractrepository.ArticleMapTagsReq{ArticleIDs: articleIDs, Status: status})
}
