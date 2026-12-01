package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"user/internal/biz/model"
)

type CheckinRecordRepo interface {
	Get(ctx context.Context, req *CheckinRecordGetReq) (*model.CheckinRecord, error)
	List(ctx context.Context, req *CheckinRecordGetReq) ([]*model.CheckinRecord, error)
	Map(ctx context.Context, req *CheckinRecordGetReq) (map[int64]*model.CheckinRecord, error)
	Count(ctx context.Context, req *CheckinRecordGetReq) (int, error)
	Page(ctx context.Context, req *CheckinRecordGetReq, page *commonmodel.PageReq) (*CheckinRecordPageResp, error)
	Exist(ctx context.Context, req *CheckinRecordGetReq) (bool, error)
	DeleteByIDs(ctx context.Context, ids []int64) error
	Upsert(ctx context.Context, record *model.CheckinRecord) (*model.CheckinRecord, error)
}

type CheckinRecordGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
	Date    *time.Time
}

type CheckinRecordPageResp struct {
	Rows []*model.CheckinRecord
	Page commonmodel.PageResp
}
