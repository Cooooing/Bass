package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
)

type ArticlePinAuditRepo interface {
	GetLatest(ctx context.Context, articleID int64) (*model.ArticlePinAudit, error)
	Append(ctx context.Context, audit *model.ArticlePinAudit) (*model.ArticlePinAudit, error)
	Page(ctx context.Context, articleID int64, page *commonmodel.PageReq) ([]*model.ArticlePinAudit, *commonmodel.PageResp, error)
	MapLatest(ctx context.Context, articleIDs []int64) (map[int64]*model.ArticlePinAudit, error)
	CountCurrentAuthorPins(ctx context.Context, authorID int64) (int, error)
}
