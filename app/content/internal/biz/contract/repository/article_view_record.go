package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
)

type ArticleViewRecordRepo interface {
	Save(ctx context.Context, record *model.ArticleViewRecord) error
	Get(ctx context.Context, req *ArticleViewRecordReq) (*model.ArticleViewRecord, error)
	List(ctx context.Context, req *ArticleViewRecordReq) ([]*model.ArticleViewRecord, error)
	Map(ctx context.Context, req *ArticleViewRecordReq) (map[int64]*model.ArticleViewRecord, error)
	Page(ctx context.Context, req *ArticleViewRecordReq, page *commonmodel.PageReq) (*ArticleViewRecordPageResp, error)
	Count(ctx context.Context, req *ArticleViewRecordReq) (int, error)
	Exist(ctx context.Context, req *ArticleViewRecordReq) (bool, error)
}

type ArticleViewRecordReq struct {
	UserID     int64
	ArticleID  *int64
	ArticleIDs []int64
}

type ArticleViewRecordPageResp struct {
	Rows []*model.ArticleViewRecord
	Page *commonmodel.PageResp
}
