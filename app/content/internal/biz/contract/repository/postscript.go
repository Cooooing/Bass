package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
	"content/internal/enum"
)

type PostscriptRepo interface {
	Save(ctx context.Context, postscript *model.Postscript) (*model.Postscript, error)
	Get(ctx context.Context, req *PostscriptGetReq) (*model.Postscript, error)
	List(ctx context.Context, req *PostscriptGetReq) ([]*model.Postscript, error)
	Map(ctx context.Context, req *PostscriptGetReq) (map[int64]*model.Postscript, error)
	Count(ctx context.Context, req *PostscriptGetReq) (int, error)
	Exist(ctx context.Context, req *PostscriptGetReq) (bool, error)
	Page(ctx context.Context, req *PostscriptGetReq, page *commonmodel.PageReq) (*PostscriptPageResp, error)
}

type PostscriptPageResp struct {
	Rows []*model.Postscript
	Page *commonmodel.PageResp
}

type PostscriptGetReq struct {
	ID           *int64
	IDs          []int64
	ArticleID    *int64
	ArticleIDs   []int64
	CreatedBy    *int64
	Restriction  *enum.ContentRestriction
	Restrictions []enum.ContentRestriction
}
