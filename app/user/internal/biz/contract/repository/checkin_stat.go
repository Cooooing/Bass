package repository

import (
	"context"

	commonmodel "common/pkg/model"

	"user/internal/biz/model"
)

type CheckinStatRepo interface {
	Get(ctx context.Context, req *CheckinStatGetReq) (*model.CheckinStat, error)
	List(ctx context.Context, req *CheckinStatGetReq) ([]*model.CheckinStat, error)
	Map(ctx context.Context, req *CheckinStatGetReq) (map[int64]*model.CheckinStat, error)
	Count(ctx context.Context, req *CheckinStatGetReq) (int, error)
	Page(ctx context.Context, req *CheckinStatGetReq, page *commonmodel.PageReq) (*CheckinStatPageResp, error)
	Exist(ctx context.Context, req *CheckinStatGetReq) (bool, error)
	DeleteByIDs(ctx context.Context, ids []int64) error
	Upsert(ctx context.Context, stat *model.CheckinStat) (*model.CheckinStat, error)
}

type CheckinStatGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
}

type CheckinStatPageResp struct {
	Rows []*model.CheckinStat
	Page commonmodel.PageResp
}
