package usecase

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ContentUsecase struct {
	tx         utilent.TxFunc
	domainRepo contractrepository.DomainRepo
}

func NewContentUsecase(
	tx utilent.TxFunc,
	domainRepo contractrepository.DomainRepo,
) *ContentUsecase {
	return &ContentUsecase{
		tx:         tx,
		domainRepo: domainRepo,
	}
}

func (d *ContentUsecase) Adds(ctx context.Context, domains []*model.Domain) ([]*model.Domain, error) {
	var (
		rows []*model.Domain
		err  error
	)
	err = d.tx(ctx, func(ctx context.Context) error {
		rows, err = d.domainRepo.Saves(ctx, domains)
		return err
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (d *ContentUsecase) Update(ctx context.Context, domain *model.Domain) (*model.Domain, error) {
	var (
		updated *model.Domain
		err     error
	)
	err = d.tx(ctx, func(ctx context.Context) error {
		updated, err = d.domainRepo.Update(ctx, domain)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

type DomainPageReq struct {
	Page        *commonmodel.PageReq
	DomainIDs   []int64
	Code        *string
	Name        *string
	Description *string
	Status      *enum.DomainStatus
	URL         *string
	Icon        *string
	IsNav       *bool
}

type DomainPageResp struct {
	Rows []*model.Domain
	Page *commonmodel.PageResp
}

func (d *ContentUsecase) Page(ctx context.Context, req *DomainPageReq) (*DomainPageResp, error) {
	if req == nil {
		req = &DomainPageReq{}
	}
	pageResp, err := d.domainRepo.Page(ctx, &contractrepository.DomainGetReq{
		Page:        req.Page,
		DomainIDs:   req.DomainIDs,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		URL:         req.URL,
		Icon:        req.Icon,
		IsNav:       req.IsNav,
	})
	if err != nil {
		return nil, err
	}
	return &DomainPageResp{
		Rows: pageResp.Rows,
		Page: pageResp.Page,
	}, nil
}

func (d *ContentUsecase) Map(ctx context.Context, domainIDs []int64, status *enum.DomainStatus) (map[int64]*model.Domain, error) {
	if len(domainIDs) == 0 {
		return map[int64]*model.Domain{}, nil
	}
	return d.domainRepo.Map(ctx, &contractrepository.DomainGetReq{DomainIDs: domainIDs, Status: status})
}
