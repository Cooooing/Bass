package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"game_idle/internal/biz/model"
	"game_idle/internal/enum"
)

// ChatMessageRepo 管理游戏内部聊天消息。
type ChatMessageRepo interface {
	Create(ctx context.Context, message *model.ChatMessage) (*model.ChatMessage, error)
	Get(ctx context.Context, req *ChatMessageListReq) (*model.ChatMessage, error)
	List(ctx context.Context, req *ChatMessageListReq) ([]*model.ChatMessage, error)
	Map(ctx context.Context, req *ChatMessageListReq) (map[int64]*model.ChatMessage, error)
	Count(ctx context.Context, req *ChatMessageListReq) (int, error)
	Exist(ctx context.Context, req *ChatMessageListReq) (bool, error)
	Page(ctx context.Context, req *ChatMessageListReq, page *commonmodel.PageReq) (*ChatMessagePageResp, error)
}

type ChatMessagePageResp struct {
	Rows []*model.ChatMessage
	Page *commonmodel.PageResp
}

type ChatMessageListReq struct {
	ChannelType enum.ChatChannelType
	ChannelID   string
	BeforeID    int64
	ID          *int64
	Size        int
}
