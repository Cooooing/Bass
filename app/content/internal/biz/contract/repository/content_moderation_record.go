package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ContentModerationRecordRepo interface {
	Save(ctx context.Context, record *model.ContentModerationRecord) (*model.ContentModerationRecord, error)
	Get(ctx context.Context, req *ContentModerationRecordGetReq) (*model.ContentModerationRecord, error)
	List(ctx context.Context, req *ContentModerationRecordGetReq) ([]*model.ContentModerationRecord, error)
	Map(ctx context.Context, req *ContentModerationRecordGetReq) (map[int64]*model.ContentModerationRecord, error)
	Count(ctx context.Context, req *ContentModerationRecordGetReq) (int, error)
	Exist(ctx context.Context, req *ContentModerationRecordGetReq) (bool, error)
	Page(ctx context.Context, req *ContentModerationRecordGetReq, page *commonmodel.PageReq) (*ContentModerationRecordPageResp, error)
}

type ContentModerationRecordPageResp struct {
	Rows []*model.ContentModerationRecord
	Page *commonmodel.PageResp
}

type ContentModerationRecordGetReq struct {
	ID         *int64
	IDs        []int64
	Target     *enum.ContentModerationTarget
	Targets    []enum.ContentModerationTarget
	TargetID   *int64
	TargetIDs  []int64
	Action     *enum.ContentModerationAction
	Actions    []enum.ContentModerationAction
	OperatorID *int64
}
