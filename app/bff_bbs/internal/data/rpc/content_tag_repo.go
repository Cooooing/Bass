package rpc

import (
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	contentv1enum "common/proto/gen/content/enum/v1"
	contentv1 "common/proto/gen/content/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.ContentTagClient = (*ContentTagClient)(nil)

type ContentTagClient struct {
	contentClient *rpc.ContentClient
}

func NewContentTagClient(
	contentClient *rpc.ContentClient,
) contractrpc.ContentTagClient {
	return &ContentTagClient{
		contentClient: contentClient,
	}
}

func (r *ContentTagClient) CreateTag(ctx context.Context, req *contractrpc.CreateTagReq) (*contractrpc.Tag, error) {
	tag := req.Tag
	var status *contentv1enum.TagStatus
	if tag.Status != nil {
		status = new(contentv1enum.TagStatus(*tag.Status))
	}
	reply, err := r.contentClient.Tag.BatchCreateTags(ctx, &contentv1.BatchCreateTags_Req{
		UserId: req.UserID,
		Tags: []*contentv1.BatchCreateTags_Req_Tag{
			{
				Code:        tag.Code,
				Name:        tag.Name,
				Description: tag.Description,
				DomainId:    tag.DomainID,
				Status:      status,
				Icon:        tag.Icon,
				Sort:        tag.Sort,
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
	return &contractrpc.Tag{
		ID:           item.GetId(),
		Code:         item.GetCode(),
		Name:         item.GetName(),
		Description:  item.Description,
		DomainID:     item.DomainId,
		Status:       new(int32(item.GetStatus())),
		Icon:         item.Icon,
		Sort:         item.GetSort(),
		ArticleCount: item.GetArticleCount(),
		CreatedBy:    item.CreatedBy,
		UpdatedBy:    item.UpdatedBy,
		CreatedAt:    new(item.GetCreatedAt().AsTime()),
		UpdatedAt:    new(item.GetUpdatedAt().AsTime()),
	}, nil
}

func (r *ContentTagClient) UpdateTag(ctx context.Context, req *contractrpc.UpdateTagReq) (*contractrpc.Tag, error) {
	tag := req.Tag
	var status *contentv1enum.TagStatus
	if tag.Status != nil {
		status = new(contentv1enum.TagStatus(*tag.Status))
	}
	reply, err := r.contentClient.Tag.UpdateTag(ctx, &contentv1.UpdateTag_Req{
		TagId:  req.TagID,
		UserId: req.UserID,
		Tag: &contentv1.UpdateTag_Req_Tag{
			Code:        tag.Code,
			Name:        tag.Name,
			Description: tag.Description,
			DomainId:    tag.DomainID,
			Status:      status,
			Icon:        tag.Icon,
			Sort:        tag.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	item := reply.GetTag()
	return &contractrpc.Tag{
		ID:           item.GetId(),
		Code:         item.GetCode(),
		Name:         item.GetName(),
		Description:  item.Description,
		DomainID:     item.DomainId,
		Status:       new(int32(item.GetStatus())),
		Icon:         item.Icon,
		Sort:         item.GetSort(),
		ArticleCount: item.GetArticleCount(),
		CreatedBy:    item.CreatedBy,
		UpdatedBy:    item.UpdatedBy,
		CreatedAt:    new(item.GetCreatedAt().AsTime()),
		UpdatedAt:    new(item.GetUpdatedAt().AsTime()),
	}, nil
}

func (r *ContentTagClient) ListTags(ctx context.Context, req *contractrpc.ListTagsReq) (*contractrpc.ListTagsResp, error) {
	query := req.Query
	if query == nil {
		query = &contractrpc.TagQuery{}
	}
	contentQuery := &contentv1.PageTags_Req_Query{
		Ids:         query.IDs,
		Code:        query.Code,
		Name:        query.Name,
		Names:       query.Names,
		Description: query.Description,
		DomainId:    query.DomainID,
	}
	if query.Status != nil {
		contentQuery.Status = new(contentv1enum.TagStatus(*query.Status))
	}
	var pageReq *commonmodel.PageReq
	if req.Page != nil {
		pageReq = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	reply, err := r.contentClient.Tag.PageTags(ctx, &contentv1.PageTags_Req{
		Page:  pageReq.ToProto(),
		Query: contentQuery,
	})
	if err != nil {
		return nil, err
	}
	rows := make([]*contractrpc.Tag, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		rows = append(rows, &contractrpc.Tag{
			ID:           item.GetId(),
			Code:         item.GetCode(),
			Name:         item.GetName(),
			Description:  item.Description,
			DomainID:     item.DomainId,
			Status:       new(int32(item.GetStatus())),
			Icon:         item.Icon,
			Sort:         item.GetSort(),
			ArticleCount: item.GetArticleCount(),
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
			CreatedAt:    new(item.GetCreatedAt().AsTime()),
			UpdatedAt:    new(item.GetUpdatedAt().AsTime()),
		})
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	return &contractrpc.ListTagsResp{
		Page: page,
		Rows: rows,
	}, nil
}

func (r *ContentTagClient) BindArticleTags(ctx context.Context, req *contractrpc.BindArticleTagsReq) error {
	_, err := r.contentClient.Tag.BindArticleTags(ctx, &contentv1.BindArticleTags_Req{
		ArticleId: req.ArticleID,
		TagIds:    req.TagIDs,
		UserId:    req.UserID,
	})
	return err
}

func (r *ContentTagClient) UnbindArticleTags(ctx context.Context, req *contractrpc.UnbindArticleTagsReq) error {
	_, err := r.contentClient.Tag.UnbindArticleTags(ctx, &contentv1.UnbindArticleTags_Req{
		ArticleId: req.ArticleID,
		TagIds:    req.TagIDs,
		UserId:    req.UserID,
	})
	return err
}

func (r *ContentTagClient) ListArticleTags(ctx context.Context, req *contractrpc.ListArticleTagsReq) ([]*contractrpc.Tag, error) {
	reply, err := r.contentClient.Tag.ListArticleTags(ctx, &contentv1.ListArticleTags_Req{
		ArticleId: req.ArticleID,
	})
	if err != nil {
		return nil, err
	}
	rows := make([]*contractrpc.Tag, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		rows = append(rows, &contractrpc.Tag{
			ID:           item.GetId(),
			Code:         item.GetCode(),
			Name:         item.GetName(),
			Description:  item.Description,
			DomainID:     item.DomainId,
			Status:       new(int32(item.GetStatus())),
			Icon:         item.Icon,
			Sort:         item.GetSort(),
			ArticleCount: item.GetArticleCount(),
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
			CreatedAt:    new(item.GetCreatedAt().AsTime()),
			UpdatedAt:    new(item.GetUpdatedAt().AsTime()),
		})
	}
	return rows, nil
}
