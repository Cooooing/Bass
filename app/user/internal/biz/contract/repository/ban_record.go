package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
)

type BanRecordRepo interface {
	Create(ctx context.Context, record *model.BanRecord) (*model.BanRecord, error)
	Get(ctx context.Context, req *BanRecordReq) (*model.BanRecord, error)
	List(ctx context.Context, req *BanRecordReq) ([]*model.BanRecord, error)
	Map(ctx context.Context, req *BanRecordReq) (map[int64]*model.BanRecord, error)
	Page(ctx context.Context, req *BanRecordReq, page *commonmodel.PageReq) (*BanRecordPageResp, error)
	Count(ctx context.Context, req *BanRecordReq) (int, error)
	Exist(ctx context.Context, req *BanRecordReq) (bool, error)
	LatestByUserID(ctx context.Context, userID int64) (*model.BanRecord, error)
}

type BanRecordReq struct {
	ID     *int64
	UserID *int64
}

type BanRecordPageResp struct {
	Rows []*model.BanRecord
	Page commonmodel.PageResp
}
