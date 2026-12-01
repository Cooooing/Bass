package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"platform/internal/biz/model"
)

type AssetRepo interface {
	CreateOrGet(ctx context.Context, row *model.Asset) (*model.Asset, error)
	Get(ctx context.Context, req *AssetReq) (*model.Asset, error)
	List(ctx context.Context, req *AssetReq) ([]*model.Asset, error)
	Map(ctx context.Context, req *AssetReq) (map[int64]*model.Asset, error)
	Page(ctx context.Context, req *AssetReq, page *commonmodel.PageReq) (*AssetPageResp, error)
	Count(ctx context.Context, req *AssetReq) (int, error)
	Exist(ctx context.Context, req *AssetReq) (bool, error)
	Block(ctx context.Context, id int64, reason string, operatorID int64) error
}

type AssetReq struct {
	ID     *int64
	IDs    []int64
	Hash   *string
	Hashes []string
}

type AssetPageResp struct {
	Rows []*model.Asset
	Page *commonmodel.PageResp
}
