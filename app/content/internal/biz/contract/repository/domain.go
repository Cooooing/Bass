package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
	"content/internal/enum"
)

type DomainRepo interface {
	Save(ctx context.Context, domain *model.Domain) (*model.Domain, error)
	Saves(ctx context.Context, domains []*model.Domain) ([]*model.Domain, error)
	Update(ctx context.Context, domain *model.Domain) (*model.Domain, error)
	Get(ctx context.Context, req *DomainGetReq) (*model.Domain, error)
	List(ctx context.Context, req *DomainGetReq) ([]*model.Domain, error)
	Map(ctx context.Context, req *DomainGetReq) (map[int64]*model.Domain, error)
	Count(ctx context.Context, req *DomainGetReq) (int, error)
	Page(ctx context.Context, req *DomainGetReq) (*DomainPageResp, error)
}

type DomainPageResp struct {
	Rows []*model.Domain
	Page *commonmodel.PageResp
}

type DomainGetReq struct {
	Page        *commonmodel.PageReq
	DomainID    *int64
	DomainIDs   []int64
	Code        *string
	Name        *string
	Description *string
	Status      *enum.DomainStatus
	URL         *string
	Icon        *string
	IsNav       *bool
}
