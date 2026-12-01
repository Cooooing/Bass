package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

type GlobalChatBarrageRepo interface {
	Get(ctx context.Context, req *GlobalChatBarrageReq) (*model.GlobalChatBarrage, error)
	List(ctx context.Context, req *GlobalChatBarrageReq) ([]*model.GlobalChatBarrage, error)
	Map(ctx context.Context, req *GlobalChatBarrageReq) (map[int64]*model.GlobalChatBarrage, error)
	Page(ctx context.Context, req *GlobalChatBarrageReq, page *commonmodel.PageReq) (*GlobalChatBarragePageResp, error)
	Count(ctx context.Context, req *GlobalChatBarrageReq) (int, error)
	Exist(ctx context.Context, req *GlobalChatBarrageReq) (bool, error)
	NextID(ctx context.Context) (int64, error)
	CreatePending(ctx context.Context, barrage *model.GlobalChatBarrage) (*model.GlobalChatBarrage, error)
	Publish(ctx context.Context, barrageID int64) (*model.GlobalChatBarrage, error)
	Cancel(ctx context.Context, barrageID int64) error
}

type GlobalChatBarrageReq struct {
	ID            *int64
	IDs           []int64
	UserID        *int64
	AfterID       *int64
	PublishedOnly bool
}

type GlobalChatBarragePageResp struct {
	Rows []*model.GlobalChatBarrage
	Page *commonmodel.PageResp
}
