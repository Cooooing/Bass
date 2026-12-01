package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
	"content/internal/enum"
)

type CommentRepo interface {
	Save(ctx context.Context, comment *model.Comment) (*model.Comment, error)
	UpdateRestriction(ctx context.Context, req *CommentUpdateRestrictionReq) error
	AddStats(ctx context.Context, req *CommentAddStatsReq) error
	Exist(ctx context.Context, req *CommentGetReq) (bool, error)
	Get(ctx context.Context, req *CommentGetReq) (*model.Comment, error)
	List(ctx context.Context, req *CommentGetReq) ([]*model.Comment, error)
	Map(ctx context.Context, commentGetReq *CommentGetReq) (map[int64]*model.Comment, error)
	Count(ctx context.Context, req *CommentGetReq) (int, error)
	Page(ctx context.Context, req *CommentGetReq) (*CommentPageResp, error)
	ListReplyPreviews(ctx context.Context, req *CommentReplyPreviewReq) ([]*CommentReplyPreview, error)
	GetArticleLastComment(ctx context.Context, req *CommentGetReq) (*model.Comment, error)
	MapArticleLastComments(ctx context.Context, req *CommentGetReq) (map[int64]*model.Comment, error)
}

type CommentUpdateRestrictionReq struct {
	CommentID   int64
	Restriction enum.ContentRestriction
	UpdatedBy   int64
}

type CommentAddStatsReq struct {
	CommentID int64
	Stats     CommentStatUpdate
	UpdatedBy *int64
}

type CommentStatUpdate struct {
	ThankCount int32
	LikeCount  int32
	ReplyCount int32
}

type CommentPageResp struct {
	Rows []*model.Comment
	Page *commonmodel.PageResp
}

type CommentGetReq struct {
	Page   *commonmodel.PageReq
	Filter *model.CommentFilter
	Scope  *model.CommentScopeFilter
}

type CommentReplyPreviewReq struct {
	Filter         *model.CommentFilter
	Scope          *model.CommentScopeFilter
	ParentIDs      []int64
	LimitPerParent int32
}

type CommentReplyPreview struct {
	ParentID int64
	Rows     []*model.Comment
}
