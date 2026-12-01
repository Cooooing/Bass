package rpc

import (
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	contentv1enum "common/proto/gen/content/enum/v1"
	contentv1 "common/proto/gen/content/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.ContentDomainClient = (*ContentDomainClient)(nil)

type ContentDomainClient struct {
	contentClient *rpc.ContentClient
}

func NewContentDomainClient(
	contentClient *rpc.ContentClient,
) contractrpc.ContentDomainClient {
	return &ContentDomainClient{
		contentClient: contentClient,
	}
}

func (r *ContentDomainClient) CreateDomain(ctx context.Context, req *contractrpc.CreateDomainReq) (*contractrpc.Domain, error) {
	domain := req.Domain
	var status *contentv1enum.DomainStatus
	if domain.Status != nil {
		status = new(contentv1enum.DomainStatus(*domain.Status))
	}
	reply, err := r.contentClient.Domain.BatchCreateDomains(ctx, &contentv1.BatchCreateDomains_Req{
		UserId: req.UserID,
		Domains: []*contentv1.BatchCreateDomains_Req_Domain{
			{
				Code:        domain.Code,
				Name:        domain.Name,
				Description: domain.Description,
				Status:      status,
				Url:         domain.URL,
				Icon:        domain.Icon,
				IsNav:       domain.IsNav,
				Sort:        domain.Sort,
			},
		},
	})
	if err != nil {
		return nil, err
	}
	rows := reply.GetRows()
	if len(rows) == 0 {
		return nil, nil
	}
	item := rows[0]
	row := &contractrpc.Domain{
		ID:          item.GetId(),
		Code:        item.GetCode(),
		Name:        item.GetName(),
		Description: item.Description,
		Status:      int32(item.GetStatus()),
		URL:         item.Url,
		Icon:        item.Icon,
		IsNav:       item.GetIsNav(),
		Sort:        item.GetSort(),
		CreatedBy:   item.CreatedBy,
		UpdatedBy:   item.UpdatedBy,
		CreatedAt:   new(item.GetCreatedAt().AsTime()),
		UpdatedAt:   new(item.GetUpdatedAt().AsTime()),
	}
	return row, nil
}

func (r *ContentDomainClient) UpdateDomain(ctx context.Context, req *contractrpc.UpdateDomainReq) (*contractrpc.Domain, error) {
	domain := req.Domain
	var status *contentv1enum.DomainStatus
	if domain.Status != nil {
		status = new(contentv1enum.DomainStatus(*domain.Status))
	}
	reply, err := r.contentClient.Domain.UpdateDomain(ctx, &contentv1.UpdateDomain_Req{
		UserId: req.UserID,
		Domain: &contentv1.UpdateDomain_Req_Domain{
			Id:          req.DomainID,
			Code:        domain.Code,
			Name:        domain.Name,
			Description: domain.Description,
			Status:      status,
			Url:         domain.URL,
			Icon:        domain.Icon,
			IsNav:       domain.IsNav,
			Sort:        domain.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	item := reply.GetDomain()
	row := &contractrpc.Domain{
		ID:          item.GetId(),
		Code:        item.GetCode(),
		Name:        item.GetName(),
		Description: item.Description,
		Status:      int32(item.GetStatus()),
		URL:         item.Url,
		Icon:        item.Icon,
		IsNav:       item.GetIsNav(),
		Sort:        item.GetSort(),
		CreatedBy:   item.CreatedBy,
		UpdatedBy:   item.UpdatedBy,
		CreatedAt:   new(item.GetCreatedAt().AsTime()),
		UpdatedAt:   new(item.GetUpdatedAt().AsTime()),
	}
	return row, nil
}

func (r *ContentDomainClient) ListDomains(ctx context.Context, req *contractrpc.ListDomainsReq) (*contractrpc.ListDomainsResp, error) {
	query := req.Query
	if query == nil {
		query = &contractrpc.DomainQuery{}
	}
	contentQuery := &contentv1.PageDomains_Req_Query{
		Ids:         query.IDs,
		Code:        query.Code,
		Name:        query.Name,
		Description: query.Description,
		Url:         query.URL,
		Icon:        query.Icon,
		IsNav:       query.IsNav,
	}
	if query.Status != nil {
		contentQuery.Status = new(contentv1enum.DomainStatus(*query.Status))
	}
	var pageReq *commonmodel.PageReq
	if req.Page != nil {
		pageReq = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	reply, err := r.contentClient.Domain.PageDomains(ctx, &contentv1.PageDomains_Req{
		Page:  pageReq.ToProto(),
		Query: contentQuery,
	})
	if err != nil {
		return nil, err
	}
	rows := make([]*contractrpc.Domain, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		row := &contractrpc.Domain{
			ID:          item.GetId(),
			Code:        item.GetCode(),
			Name:        item.GetName(),
			Description: item.Description,
			Status:      int32(item.GetStatus()),
			URL:         item.Url,
			Icon:        item.Icon,
			IsNav:       item.GetIsNav(),
			Sort:        item.GetSort(),
			CreatedBy:   item.CreatedBy,
			UpdatedBy:   item.UpdatedBy,
			CreatedAt:   new(item.GetCreatedAt().AsTime()),
			UpdatedAt:   new(item.GetUpdatedAt().AsTime()),
		}
		rows = append(rows, row)
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	return &contractrpc.ListDomainsResp{
		Page: page,
		Rows: rows,
	}, nil
}
