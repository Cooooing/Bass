package repository

import (
	"context"

	commonmodel "common/pkg/model"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ArticleActionRecordRepo interface {
	Save(ctx context.Context, record *model.ArticleActionRecord) (bool, error)
	TransitionStatus(ctx context.Context, req *ArticleActionRecordReq, from enum.ContentActionStatus, to enum.ContentActionStatus) (bool, error)
	Delete(ctx context.Context, req *ArticleActionRecordDeleteReq) (int, error)
	Exist(ctx context.Context, req *ArticleActionRecordReq) (bool, error)
	Get(ctx context.Context, req *ArticleActionRecordReq) (*model.ArticleActionRecord, error)
	List(ctx context.Context, req *ArticleActionRecordReq) ([]*model.ArticleActionRecord, error)
	Map(ctx context.Context, req *ArticleActionRecordReq) (map[int64]*model.ArticleActionRecord, error)
	Count(ctx context.Context, req *ArticleActionRecordReq) (int, error)
	Page(ctx context.Context, req *ArticleActionRecordReq) (*ArticleActionRecordPageResp, error)
}

type ArticleActionRecordDeleteReq struct {
	ArticleID int64
	UserID    int64
	Action    enum.ArticleAction
}

type ArticleActionRecordPageResp struct {
	Rows []*model.ArticleActionRecord
	Page *commonmodel.PageResp
}

type ArticleActionRecordReq struct {
	Page                 *commonmodel.PageReq
	OrderByCreatedAtDesc bool
	ID                   *int64
	IDs                  []int64
	ArticleID            *int64
	ArticleIDs           []int64
	UserID               *int64
	UserIDs              []int64
	Type                 *enum.ArticleAction
	Types                []enum.ArticleAction
	Status               *enum.ContentActionStatus
}
