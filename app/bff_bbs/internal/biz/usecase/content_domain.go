package usecase

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	bbscontentv1enum "common/proto/gen/bff_bbs/content/enum/v1"
	bbscontentv1 "common/proto/gen/bff_bbs/content/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

type ContentDomainUsecase struct {
	contentDomainClient contractrpc.ContentDomainClient
}

func NewContentDomainUsecase(
	contentDomainClient contractrpc.ContentDomainClient,
) *ContentDomainUsecase {
	return &ContentDomainUsecase{
		contentDomainClient: contentDomainClient,
	}
}

type ContentDomainSave struct {
	Code        string
	Name        string
	Description *string
	Status      *bbscontentv1enum.DomainStatus
	URL         *string
	Icon        *string
	IsNav       bool
	Sort        int32
}

type CreateDomainReq struct {
	UserID int64
	Domain *ContentDomainSave
}

func (u *ContentDomainUsecase) CreateDomain(ctx context.Context, req *CreateDomainReq) (*contractrpc.Domain, error) {
	if req == nil || req.Domain == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_DOMAIN_INVALID)
	}
	domain := req.Domain
	var status *int32
	if domain.Status != nil {
		status = new(int32(*domain.Status))
	}
	resp, err := u.contentDomainClient.CreateDomain(ctx, &contractrpc.CreateDomainReq{
		UserID: req.UserID,
		Domain: &contractrpc.DomainSave{
			Code:        domain.Code,
			Name:        domain.Name,
			Description: domain.Description,
			Status:      status,
			URL:         domain.URL,
			Icon:        domain.Icon,
			IsNav:       domain.IsNav,
			Sort:        domain.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type UpdateDomainReq struct {
	UserID   int64
	DomainID int64
	Domain   *ContentDomainSave
}

func (u *ContentDomainUsecase) UpdateDomain(ctx context.Context, req *UpdateDomainReq) (*contractrpc.Domain, error) {
	if req == nil || req.Domain == nil || req.DomainID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_DOMAIN_INVALID)
	}
	domain := req.Domain
	var status *int32
	if domain.Status != nil {
		status = new(int32(*domain.Status))
	}
	resp, err := u.contentDomainClient.UpdateDomain(ctx, &contractrpc.UpdateDomainReq{
		UserID:   req.UserID,
		DomainID: req.DomainID,
		Domain: &contractrpc.DomainSave{
			Code:        domain.Code,
			Name:        domain.Name,
			Description: domain.Description,
			Status:      status,
			URL:         domain.URL,
			Icon:        domain.Icon,
			IsNav:       domain.IsNav,
			Sort:        domain.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type ListDomainsReq struct {
	Page  *commonmodel.PageReq
	Query *bbscontentv1.ListDomains_Req_DomainQuery
}

type ListDomainsResp struct {
	Page *commonmodel.PageResp
	Rows []*contractrpc.Domain
}

func (u *ContentDomainUsecase) ListDomains(ctx context.Context, req *ListDomainsReq) (*ListDomainsResp, error) {
	if req == nil {
		req = &ListDomainsReq{}
	}
	var page *commonmodel.PageReq
	if req.Page != nil {
		page = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	query := &contractrpc.DomainQuery{}
	if req.Query != nil {
		query.IDs = req.Query.GetIds()
		query.Code = req.Query.Code
		query.Name = req.Query.Name
		query.Description = req.Query.Description
		query.URL = req.Query.Url
		query.Icon = req.Query.Icon
		query.IsNav = req.Query.IsNav
		if req.Query.Status != nil {
			query.Status = new(int32(req.Query.GetStatus()))
		}
	}
	if query.Status == nil {
		query.Status = new(int32(bbscontentv1enum.DomainStatus_DOMAIN_STATUS_ENABLED))
	}
	resp, err := u.contentDomainClient.ListDomains(ctx, &contractrpc.ListDomainsReq{
		Page:  page,
		Query: query,
	})
	if err != nil {
		return nil, err
	}
	return &ListDomainsResp{
		Page: resp.Page,
		Rows: resp.Rows,
	}, nil
}
