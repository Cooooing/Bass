package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

type GlobalChatMessageRepo interface {
	Get(ctx context.Context, req *GlobalChatMessageReq) (*model.GlobalChatMessage, error)
	List(ctx context.Context, req *GlobalChatMessageReq) ([]*model.GlobalChatMessage, error)
	Map(ctx context.Context, req *GlobalChatMessageReq) (map[int64]*model.GlobalChatMessage, error)
	Page(ctx context.Context, req *GlobalChatMessageReq, page *commonmodel.PageReq) (*GlobalChatMessagePageResp, error)
	Count(ctx context.Context, req *GlobalChatMessageReq) (int, error)
	Exist(ctx context.Context, req *GlobalChatMessageReq) (bool, error)
	Save(ctx context.Context, message *model.GlobalChatMessage) (*model.GlobalChatMessage, error)
	Revoke(ctx context.Context, messageID, userID int64) (*model.GlobalChatMessage, error)
}

type GlobalChatMessageReq struct {
	ID              *int64
	IDs             []int64
	SenderID        *int64
	ClientMessageID *string
	BeforeID        *int64
}

type GlobalChatMessagePageResp struct {
	Rows []*model.GlobalChatMessage
	Page *commonmodel.PageResp
}
