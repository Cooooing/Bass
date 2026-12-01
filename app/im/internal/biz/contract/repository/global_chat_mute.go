package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

type GlobalChatMuteRepo interface {
	Get(ctx context.Context, req *GlobalChatMuteReq) (*model.GlobalChatMute, error)
	List(ctx context.Context, req *GlobalChatMuteReq) ([]*model.GlobalChatMute, error)
	Map(ctx context.Context, req *GlobalChatMuteReq) (map[int64]*model.GlobalChatMute, error)
	Page(ctx context.Context, req *GlobalChatMuteReq, page *commonmodel.PageReq) (*GlobalChatMutePageResp, error)
	Count(ctx context.Context, req *GlobalChatMuteReq) (int, error)
	Exist(ctx context.Context, req *GlobalChatMuteReq) (bool, error)
	Save(ctx context.Context, mute *model.GlobalChatMute) error
	Delete(ctx context.Context, userID int64) error
}

type GlobalChatMuteReq struct {
	UserID  *int64
	UserIDs []int64
}

type GlobalChatMutePageResp struct {
	Rows []*model.GlobalChatMute
	Page *commonmodel.PageResp
}
