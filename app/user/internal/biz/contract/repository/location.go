package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
)

type LocationRepo interface {
	Get(ctx context.Context, req *LocationGetReq) (*model.Location, error)
	List(ctx context.Context, req *LocationGetReq) ([]*model.Location, error)
	Map(ctx context.Context, req *LocationGetReq) (map[int64]*model.Location, error)
	Count(ctx context.Context, req *LocationGetReq) (int, error)
	Page(ctx context.Context, req *LocationGetReq, page *commonmodel.PageReq) (*LocationPageResp, error)
	Exist(ctx context.Context, req *LocationGetReq) (bool, error)
	DeleteByIDs(ctx context.Context, ids []int64) error
	Upsert(ctx context.Context, location *model.Location) (*model.Location, error)
}

type LocationGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
}

type LocationPageResp struct {
	Rows []*model.Location
	Page commonmodel.PageResp
}
