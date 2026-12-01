package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"content/internal/biz/model"
)

type MoonbreezeRepo interface {
	Create(ctx context.Context, moonbreeze *model.Moonbreeze) (*model.Moonbreeze, error)
	Get(ctx context.Context, req *MoonbreezeReq) (*model.Moonbreeze, error)
	List(ctx context.Context, req *MoonbreezeReq) ([]*model.Moonbreeze, error)
	Map(ctx context.Context, req *MoonbreezeReq) (map[int64]*model.Moonbreeze, error)
	Page(ctx context.Context, req *MoonbreezeReq, page *commonmodel.PageReq) (*MoonbreezePageResp, error)
	Count(ctx context.Context, req *MoonbreezeReq) (int, error)
	Exist(ctx context.Context, req *MoonbreezeReq) (bool, error)
}

type MoonbreezeReq struct {
	AuthorIDs         []int64
	ExcludedAuthorIDs []int64
	BeforeAt          *time.Time
	BeforeID          *int64
}

type MoonbreezePageResp struct {
	Rows []*model.Moonbreeze
}
