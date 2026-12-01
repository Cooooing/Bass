package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
	"content/internal/enum"
)

type TagRepo interface {
	Save(ctx context.Context, tag *model.Tag) (*model.Tag, error)
	Saves(ctx context.Context, tags []*model.Tag) ([]*model.Tag, error)
	Update(ctx context.Context, tag *model.Tag) (*model.Tag, error)
	Get(ctx context.Context, req *TagGetReq) (*model.Tag, error)
	List(ctx context.Context, req *TagGetReq) ([]*model.Tag, error)
	Map(ctx context.Context, req *TagGetReq) (map[int64]*model.Tag, error)
	Count(ctx context.Context, req *TagGetReq) (int, error)
	Exist(ctx context.Context, req *TagGetReq) (bool, error)
	AddArticleCount(ctx context.Context, req *TagAddArticleCountReq) error
	Page(ctx context.Context, req *TagGetReq, page *commonmodel.PageReq) (*TagPageResp, error)
}

type TagPageResp struct {
	Rows []*model.Tag
	Page *commonmodel.PageResp
}

type TagGetReq struct {
	TagID       *int64
	TagIDs      []int64
	UserID      *int64
	Code        *string
	Name        *string
	Names       []string
	Description *string
	Status      *enum.TagStatus
	DomainID    *int64
}

type TagAddArticleCountReq struct {
	TagIDs []int64
	Delta  int32
}
