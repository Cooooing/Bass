package usecase

import (
	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"time"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ArticleAccessUsecase struct{}

func NewArticleAccessUsecase() *ArticleAccessUsecase {
	return &ArticleAccessUsecase{}
}

func (u *ArticleAccessUsecase) BuildScope(ctx context.Context, access *model.ContentAccess, _ *model.ArticleFilter) (*model.ArticleScopeFilter, error) {
	access, err := access.Normalize(enum.ContentAccessScopeGuest)
	if err != nil {
		return nil, err
	}
	scope := &model.ArticleScopeFilter{}
	switch access.Scope {
	case enum.ContentAccessScopeGuest:
		published := enum.ArticlePublishStatusPublished
		public := enum.ArticleVisibilityPublic
		none := enum.ContentRestrictionNone
		locked := enum.ContentRestrictionLocked
		scope.PublishStatus = new(published)
		scope.Visibility = new(public)
		scope.Restrictions = []enum.ContentRestriction{none, locked}
		scope.PublicVisibleOnly = true
	case enum.ContentAccessScopeUser:
		published := enum.ArticlePublishStatusPublished
		public := enum.ArticleVisibilityPublic
		none := enum.ContentRestrictionNone
		locked := enum.ContentRestrictionLocked
		scope.PublishStatus = new(published)
		scope.Visibility = new(public)
		scope.Restrictions = []enum.ContentRestriction{none, locked}
		scope.PublicVisibleOnly = true
	case enum.ContentAccessScopeAuthor:
		scope.AuthorID = new(access.ActorUserID)
	case enum.ContentAccessScopeAdmin, enum.ContentAccessScopeInternalTask:
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return scope, nil
}

func (u *ArticleAccessUsecase) CanGet(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize(enum.ContentAccessScopeGuest)
	if err != nil {
		return err
	}
	if article == nil || article.DeletedAt != nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	return article.CanView(access)
}

func (u *ArticleAccessUsecase) CanCreateDraft(ctx context.Context, access *model.ContentAccess) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeAuthor {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return nil
}

func (u *ArticleAccessUsecase) CanUpdateDraft(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeAuthor {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanEditDraft(access.ActorUserID)
}

func (u *ArticleAccessUsecase) CanPublish(ctx context.Context, access *model.ContentAccess, article *model.Article, now time.Time) error {
	access, err := access.Normalize(enum.ContentAccessScopeInternalTask)
	if err != nil {
		return err
	}
	switch access.Scope {
	case enum.ContentAccessScopeAuthor:
		return article.CanPublish(access, nil, now)
	case enum.ContentAccessScopeInternalTask:
		return article.CanPublish(access, nil, now)
	default:
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
}

func (u *ArticleAccessUsecase) CanCancelPublish(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeAuthor {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanCancelSchedule(access.ActorUserID)
}

func (u *ArticleAccessUsecase) CanArchive(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeAuthor {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanArchive(access.ActorUserID)
}

func (u *ArticleAccessUsecase) CanUnarchive(ctx context.Context, access *model.ContentAccess, _ *model.Article) error {
	return u.CanManage(ctx, access)
}

func (u *ArticleAccessUsecase) CanManage(ctx context.Context, access *model.ContentAccess) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeAdmin {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return nil
}

func (u *ArticleAccessUsecase) CanInteract(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeUser {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if article.IsAuthor(access.ActorUserID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanInteract()
}

func (u *ArticleAccessUsecase) CanBindTags(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope == enum.ContentAccessScopeAdmin {
		return nil
	}
	if access.Scope != enum.ContentAccessScopeAuthor {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanEditDraft(access.ActorUserID)
}

func (u *ArticleAccessUsecase) CanAddPostscript(ctx context.Context, access *model.ContentAccess, article *model.Article) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if access.Scope != enum.ContentAccessScopeUser {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	return article.CanAddPostscript(access.ActorUserID)
}

func (u *ArticleAccessUsecase) CanViewRewardContent(ctx context.Context, access *model.ContentAccess, article *model.Article, rewarded bool) error {
	access, err := access.Normalize(enum.ContentAccessScopeGuest)
	if err != nil {
		return err
	}
	if access.Scope == enum.ContentAccessScopeAdmin || article.IsAuthor(access.ActorUserID) || rewarded {
		return nil
	}
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
}
