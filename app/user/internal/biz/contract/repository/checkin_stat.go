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
	Page(ctx context.Context, req *CheckinStatPageReq) (*CheckinStatPageResp, error)
	UpsertStat(ctx context.Context, stat *model.CheckinStat) (*model.CheckinStat, error)
}

type CheckinStatGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
}

type CheckinStatPageReq struct {
	Page  commonmodel.PageReq
	Query CheckinStatGetReq
}

type CheckinStatPageResp struct {
	Rows []*model.CheckinStat
	Page commonmodel.PageResp
}
