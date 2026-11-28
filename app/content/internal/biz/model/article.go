package model

import (
	"fmt"
	"strings"
	"time"

	"common/pkg/apperror"
	"common/pkg/util"
	cerrors "common/proto/gen/common/errors/v1"

	"content/internal/enum"
)

type Article struct {
	ID                int64
	Title             string
	Content           string
	HasPostscript     bool
	RewardContent     *string
	RewardPoints      *int32
	RewardSetupPoints *int64
	PublishStatus     enum.ArticlePublishStatus
	Visibility        enum.ArticleVisibility
	Restriction       enum.ContentRestriction
	Type              enum.ArticleType
	Statement         *string
	Commentable       bool
	PinnedID          *int64
	IsPinned          bool
	PinRank           int32
	PinStartedAt      *time.Time
	Pin               *ArticlePin
	AcceptedCommentID *int64
	Poll              *ArticlePoll
	Lottery           *ArticleLottery
	PublishedAt       *time.Time
	PublishedCity     *string
	EditedAt          *time.Time
	ViewCount         int32
	ThankCount        int32
	LikeCount         int32
	CollectCount      int32
	WatchCount        int32
	RewardCount       int32
	ReplyCount        int32
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	CreatedBy         *int64
	UpdatedBy         *int64
	DeletedAt         *time.Time
}

// ArticlePin 表示文章当前置顶快照。
type ArticlePin struct {
	PinnedAt *time.Time
	Duration *time.Duration
}

// IsEffectivelyPinned reports whether a pin is eligible for public display and ordering.
func (a *Article) IsEffectivelyPinned() bool {
	return a != nil &&
		a.IsPinned &&
		a.PinStartedAt != nil &&
		a.PublishStatus == enum.ArticlePublishStatusPublished &&
		a.Visibility == enum.ArticleVisibilityPublic &&
		a.Restriction == enum.ContentRestrictionNone
}

func (a *Article) FormatContent() {
	a.Content = util.LuteEngine.FormatStr(fmt.Sprintf("%s_%d", "article_content", a.ID), a.Content)
}

func (a *Article) IsAuthor(userID int64) bool {
	return a != nil && a.CreatedBy != nil && *a.CreatedBy == userID
}

func (a *Article) IsPublicVisible() bool {
	if a == nil || a.DeletedAt != nil || a.Visibility != enum.ArticleVisibilityPublic {
		return false
	}
	if a.PublishStatus != enum.ArticlePublishStatusPublished && a.PublishStatus != enum.ArticlePublishStatusArchived {
		return false
	}
	return a.Restriction == enum.ContentRestrictionNone || a.Restriction == enum.ContentRestrictionLocked
}

func (a *Article) CanCreateDraft() error {
	if a == nil || (a.Type != enum.ArticleTypeNormal && a.Type != enum.ArticleTypeQA && a.Type != enum.ArticleTypePoll && a.Type != enum.ArticleTypeLottery) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_INVALID_ARTICLE_TYPE)
	}
	return a.ValidateReward()
}

// ValidateReward 要求打赏区内容与固定积分价格成对配置。
func (a *Article) ValidateReward() error {
	if a == nil || (a.RewardContent == nil) != (a.RewardPoints == nil) || (a.RewardContent != nil && strings.TrimSpace(*a.RewardContent) == "") || (a.RewardPoints != nil && *a.RewardPoints <= 0) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return nil
}

func (a *Article) CanEditDraft(operatorID int64) error {
	if a == nil || !a.IsAuthor(operatorID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if (a.Type != enum.ArticleTypeNormal && a.Type != enum.ArticleTypeQA && a.Type != enum.ArticleTypePoll && a.Type != enum.ArticleTypeLottery) || a.PublishStatus != enum.ArticlePublishStatusDraft || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return nil
}

func (a *Article) CanPublish(access *ContentAccess, publishAt *time.Time, now time.Time) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	if a == nil || (a.Type != enum.ArticleTypeNormal && a.Type != enum.ArticleTypeQA && a.Type != enum.ArticleTypePoll && a.Type != enum.ArticleTypeLottery) || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	switch access.Scope {
	case enum.ContentAccessScopeAuthor:
		if !a.IsAuthor(access.ActorUserID) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
		}
		if publishAt != nil {
			if a.PublishStatus != enum.ArticlePublishStatusDraft {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
			}
			if !publishAt.After(now) {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_INVALID_ARTICLE_STATUS)
			}
			return nil
		}
		if a.PublishStatus != enum.ArticlePublishStatusDraft {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
		}
		return nil
	case enum.ContentAccessScopeInternalTask:
		if a.PublishStatus != enum.ArticlePublishStatusDraft {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
		}
		return nil
	default:
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
}

func (a *Article) CanCancelSchedule(operatorID int64) error {
	if a == nil || !a.IsAuthor(operatorID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if (a.Type != enum.ArticleTypeNormal && a.Type != enum.ArticleTypeQA && a.Type != enum.ArticleTypePoll && a.Type != enum.ArticleTypeLottery) || a.PublishStatus != enum.ArticlePublishStatusDraft || a.PublishedAt == nil || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return nil
}

func (a *Article) CanArchive(operatorID int64) error {
	if a == nil || !a.IsAuthor(operatorID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if a.PublishStatus != enum.ArticlePublishStatusPublished || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return nil
}

func (a *Article) CanAddPostscript(operatorID int64) error {
	if a == nil || !a.IsAuthor(operatorID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if a.PublishStatus != enum.ArticlePublishStatusPublished || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return nil
}

func (a *Article) CanInteract() error {
	if a == nil || a.PublishStatus != enum.ArticlePublishStatusPublished || a.Visibility != enum.ArticleVisibilityPublic || a.Restriction != enum.ContentRestrictionNone {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return nil
}

func (a *Article) CanComment() error {
	if err := a.CanInteract(); err != nil {
		return err
	}
	if !a.Commentable {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_COMMENTABLE)
	}
	return nil
}

func (a *Article) CanView(access *ContentAccess) error {
	access, err := access.Normalize(enum.ContentAccessScopeGuest)
	if err != nil {
		return err
	}
	if a == nil || a.DeletedAt != nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_NOT_FOUND)
	}
	if access.Scope == enum.ContentAccessScopeAdmin || access.Scope == enum.ContentAccessScopeInternalTask {
		return nil
	}
	if a.Restriction == enum.ContentRestrictionHidden {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if a.IsPublicVisible() {
		return nil
	}
	if (access.Scope == enum.ContentAccessScopeUser || access.Scope == enum.ContentAccessScopeAuthor) && a.IsAuthor(access.ActorUserID) {
		return nil
	}
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
}
