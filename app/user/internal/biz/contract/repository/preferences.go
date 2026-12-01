package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
)

type PreferencesRepo interface {
	Get(ctx context.Context, req *PreferencesGetReq) (*model.Preferences, error)
	List(ctx context.Context, req *PreferencesGetReq) ([]*model.Preferences, error)
	Map(ctx context.Context, req *PreferencesGetReq) (map[int64]*model.Preferences, error)
	Count(ctx context.Context, req *PreferencesGetReq) (int, error)
	Page(ctx context.Context, req *PreferencesGetReq, page *commonmodel.PageReq) (*PreferencesPageResp, error)
	Exist(ctx context.Context, req *PreferencesGetReq) (bool, error)
	DeleteByIDs(ctx context.Context, ids []int64) error
	Upsert(ctx context.Context, preferences *model.Preferences) (*model.Preferences, error)
}

type PreferencesGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
}

type PreferencesPageResp struct {
	Rows []*model.Preferences
	Page commonmodel.PageResp
}
