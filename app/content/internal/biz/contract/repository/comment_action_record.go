package repository

import (
	"context"

	commonmodel "common/pkg/model"

	"content/internal/biz/model"
	"content/internal/enum"
)

type CommentActionRecordRepo interface {
	Save(ctx context.Context, record *model.CommentActionRecord) (bool, error)
	TransitionStatus(ctx context.Context, req *CommentActionRecordReq, from enum.ContentActionStatus, to enum.ContentActionStatus) (bool, error)
	Delete(ctx context.Context, req *CommentActionRecordDeleteReq) (int, error)
	Exist(ctx context.Context, req *CommentActionRecordReq) (bool, error)
	Get(ctx context.Context, req *CommentActionRecordReq) (*model.CommentActionRecord, error)
	List(ctx context.Context, req *CommentActionRecordReq) ([]*model.CommentActionRecord, error)
	Map(ctx context.Context, req *CommentActionRecordReq) (map[int64]*model.CommentActionRecord, error)
	Count(ctx context.Context, req *CommentActionRecordReq) (int, error)
	Page(ctx context.Context, req *CommentActionRecordReq) (*CommentActionRecordPageResp, error)
}

type CommentActionRecordDeleteReq struct {
	CommentID int64
	UserID    int64
	Action    enum.CommentAction
}

type CommentActionRecordPageResp struct {
	Rows []*model.CommentActionRecord
	Page *commonmodel.PageResp
}

type CommentActionRecordReq struct {
	Page       *commonmodel.PageReq
	ID         *int64
	IDs        []int64
	CommentID  *int64
	CommentIDs []int64
	UserID     *int64
	UserIDs    []int64
	Type       *enum.CommentAction
	Types      []enum.CommentAction
	Status     *enum.ContentActionStatus
}
