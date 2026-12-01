package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ArticleRepo interface {
	Save(ctx context.Context, article *model.Article) (*model.Article, error)
	Update(ctx context.Context, article *model.Article) (*model.Article, error)
	UpdatePublishStatus(ctx context.Context, req *ArticleUpdatePublishStatusReq) error
	UpdateVisibility(ctx context.Context, req *ArticleUpdateVisibilityReq) error
	UpdateRestriction(ctx context.Context, req *ArticleUpdateRestrictionReq) error
	DiscardDraft(ctx context.Context, articleID int64) error
	UpdateHasPostscript(ctx context.Context, req *ArticleUpdateHasPostscriptReq) error
	TryPublish(ctx context.Context, req *ArticleTryPublishReq) error
	ConfirmPublish(ctx context.Context, req *ArticleConfirmPublishReq) error
	CancelPublish(ctx context.Context, articleID int64) error
	UpdatePinnedComment(ctx context.Context, req *ArticleUpdatePinnedCommentReq) error
	UpdatePinProjection(ctx context.Context, req *ArticleUpdatePinProjectionReq) error
	AddStats(ctx context.Context, req *ArticleAddStatsReq) error
	ReplaceTags(ctx context.Context, req *ArticleReplaceTagsReq) error
	BindTags(ctx context.Context, req *ArticleTagBindReq) ([]int64, error)
	UnbindTags(ctx context.Context, req *ArticleTagBindReq) ([]int64, error)
	ListTags(ctx context.Context, articleID int64) ([]*model.Tag, error)
	MapTags(ctx context.Context, req *ArticleMapTagsReq) (map[int64][]*model.Tag, error)
	Exist(ctx context.Context, req *ArticleGetReq) (bool, error)
	Get(ctx context.Context, req *ArticleGetReq) (*model.Article, error)
	List(ctx context.Context, req *ArticleGetReq) ([]*model.Article, error)
	Map(ctx context.Context, req *ArticleGetReq) (map[int64]*model.Article, error)
	Count(ctx context.Context, req *ArticleGetReq) (int, error)
	Page(ctx context.Context, req *ArticleGetReq) (*ArticlePageResp, error)
}

type ArticleUpdatePinProjectionReq struct {
	ArticleID         int64
	ExpectedIsPinned  bool
	ExpectedPinRank   int32
	ExpectedUpdatedAt *time.Time
	IsPinned          bool
	PinRank           int32
	PinStartedAt      *time.Time
	UpdatedBy         int64
}

type ArticleUpdatePublishStatusReq struct {
	ArticleID          int64
	PublishStatus      enum.ArticlePublishStatus
	Visibility         enum.ArticleVisibility
	PublishedAt        *time.Time
	ClearPublished     bool
	PublishedCity      *string
	ClearPublishedCity bool
	UpdatedBy          *int64
}

type ArticleTryPublishReq struct {
	ArticleID         int64
	RewardSetupPoints *int64
}

type ArticleConfirmPublishReq struct {
	ArticleID     int64
	PublishedAt   time.Time
	PublishedCity *string
	UpdatedBy     *int64
}

type ArticleUpdateVisibilityReq struct {
	ArticleID  int64
	Visibility enum.ArticleVisibility
	UpdatedBy  int64
}

type ArticleUpdateRestrictionReq struct {
	ArticleID   int64
	Restriction enum.ContentRestriction
	UpdatedBy   int64
}

type ArticleUpdateHasPostscriptReq struct {
	ArticleID     int64
	HasPostscript bool
	UpdatedBy     int64
}

type ArticleUpdatePinnedCommentReq struct {
	ArticleID int64
	PinnedID  *int64
	UpdatedBy int64
}

type ArticleAddStatsReq struct {
	ArticleID int64
	Stats     ArticleStatUpdate
	UpdatedBy *int64
}

type ArticleReplaceTagsReq struct {
	ArticleID int64
	TagIDs    []int64
}

type ArticleTagBindReq struct {
	ArticleID int64
	TagIDs    []int64
}

type ArticleMapTagsReq struct {
	ArticleIDs []int64
	Status     *enum.TagStatus
}

type ArticleStatUpdate struct {
	ViewCount    int32
	ThankCount   int32
	LikeCount    int32
	CollectCount int32
	WatchCount   int32
	RewardCount  int32
	ReplyCount   int32
}

type ArticlePageResp struct {
	Rows []*model.Article
	Page *commonmodel.PageResp
}

type ArticleGetReq struct {
	Page   *commonmodel.PageReq
	Filter *model.ArticleFilter
	Scope  *model.ArticleScopeFilter
}
type ArticleActionRecordRepo interface {
	Save(ctx context.Context, record *model.ArticleActionRecord) (bool, error)
	TransitionStatus(ctx context.Context, req *ArticleActionRecordReq, from enum.ContentActionStatus, to enum.ContentActionStatus) (bool, error)
	Delete(ctx context.Context, req *ArticleActionRecordDeleteReq) (int, error)
	Exist(ctx context.Context, req *ArticleActionRecordReq) (bool, error)
	Get(ctx context.Context, req *ArticleActionRecordReq) (*model.ArticleActionRecord, error)
	List(ctx context.Context, req *ArticleActionRecordReq) ([]*model.ArticleActionRecord, error)
	Map(ctx context.Context, req *ArticleActionRecordReq) (map[int64]*model.ArticleActionRecord, error)
	Count(ctx context.Context, req *ArticleActionRecordReq) (int, error)
	Page(ctx context.Context, req *ArticleActionRecordReq) (*ArticleActionRecordPageResp, error)
}

type ArticleActionRecordDeleteReq struct {
	ArticleID int64
	UserID    int64
	Action    enum.ArticleAction
}

type ArticleActionRecordPageResp struct {
	Rows []*model.ArticleActionRecord
	Page *commonmodel.PageResp
}

type ArticleActionRecordReq struct {
	Page                 *commonmodel.PageReq
	OrderByCreatedAtDesc bool
	ID                   *int64
	IDs                  []int64
	ArticleID            *int64
	ArticleIDs           []int64
	UserID               *int64
	UserIDs              []int64
	Type                 *enum.ArticleAction
	Types                []enum.ArticleAction
	Status               *enum.ContentActionStatus
}
