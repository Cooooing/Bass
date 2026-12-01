package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
)

type ArticleViewRecordRepo interface {
	Save(ctx context.Context, record *model.ArticleViewRecord) error
	Page(ctx context.Context, req *ArticleViewRecordPageReq) (*ArticleViewRecordPageResp, error)
}

type ArticleViewRecordPageReq struct {
	UserID int64
	Page   *commonmodel.PageReq
}

type ArticleViewRecordPageResp struct {
	Rows []*model.ArticleViewRecord
	Page *commonmodel.PageResp
}
