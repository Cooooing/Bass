package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
)

type ArticlePinAuditRepo interface {
	Get(ctx context.Context, req *ArticlePinAuditReq) (*model.ArticlePinAudit, error)
	List(ctx context.Context, req *ArticlePinAuditReq) ([]*model.ArticlePinAudit, error)
	Map(ctx context.Context, req *ArticlePinAuditReq) (map[int64]*model.ArticlePinAudit, error)
	Page(ctx context.Context, req *ArticlePinAuditReq, page *commonmodel.PageReq) (*ArticlePinAuditPageResp, error)
	Count(ctx context.Context, req *ArticlePinAuditReq) (int, error)
	Exist(ctx context.Context, req *ArticlePinAuditReq) (bool, error)
	GetLatest(ctx context.Context, articleID int64) (*model.ArticlePinAudit, error)
	Append(ctx context.Context, audit *model.ArticlePinAudit) (*model.ArticlePinAudit, error)
	MapLatest(ctx context.Context, articleIDs []int64) (map[int64]*model.ArticlePinAudit, error)
	CountCurrentAuthorPins(ctx context.Context, authorID int64) (int, error)
}

type ArticlePinAuditReq struct {
	ArticleID  *int64
	ArticleIDs []int64
}

type ArticlePinAuditPageResp struct {
	Rows []*model.ArticlePinAudit
	Page *commonmodel.PageResp
}
