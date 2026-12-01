package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

type PrivateChatMessageRepo interface {
	Get(ctx context.Context, req *PrivateChatMessageReq) (*model.PrivateChatMessage, error)
	List(ctx context.Context, req *PrivateChatMessageReq) ([]*model.PrivateChatMessage, error)
	Map(ctx context.Context, req *PrivateChatMessageReq) (map[int64]*model.PrivateChatMessage, error)
	Page(ctx context.Context, req *PrivateChatMessageReq, page *commonmodel.PageReq) (*PrivateChatMessagePageResp, error)
	Count(ctx context.Context, req *PrivateChatMessageReq) (int, error)
	Exist(ctx context.Context, req *PrivateChatMessageReq) (bool, error)
	Save(ctx context.Context, message *model.PrivateChatMessage) (*model.PrivateChatMessage, error)
	Revoke(ctx context.Context, messageID, userID int64) (*model.PrivateChatMessage, error)
}

type PrivateChatMessageReq struct {
	ID              *int64
	IDs             []int64
	SenderID        *int64
	ReceiverID      *int64
	UserID          *int64
	CounterpartID   *int64
	ClientMessageID *string
	BeforeID        *int64
}

type PrivateChatMessagePageResp struct {
	Rows []*model.PrivateChatMessage
	Page *commonmodel.PageResp
}
