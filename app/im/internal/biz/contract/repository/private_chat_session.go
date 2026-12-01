package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

type PrivateChatSessionRepo interface {
	Get(ctx context.Context, req *PrivateChatSessionReq) (*model.PrivateChatSession, error)
	List(ctx context.Context, req *PrivateChatSessionReq) ([]*model.PrivateChatSession, error)
	Map(ctx context.Context, req *PrivateChatSessionReq) (map[int64]*model.PrivateChatSession, error)
	Page(ctx context.Context, req *PrivateChatSessionReq, page *commonmodel.PageReq) (*PrivateChatSessionPageResp, error)
	Count(ctx context.Context, req *PrivateChatSessionReq) (int, error)
	Exist(ctx context.Context, req *PrivateChatSessionReq) (bool, error)
	CountUnread(ctx context.Context, userID int64) (uint32, error)
	Save(ctx context.Context, session *model.PrivateChatSession) (*model.PrivateChatSession, error)
	UpdateAfterSend(ctx context.Context, req *PrivateChatSessionUpdateAfterSendReq) error
	MarkRead(ctx context.Context, userID, counterpartID, lastReadMessageID int64) error
	SetMuted(ctx context.Context, userID, counterpartID int64, muted bool) error
	SetPinned(ctx context.Context, userID, counterpartID int64, pinned bool) error
}

type PrivateChatSessionReq struct {
	ID            *int64
	IDs           []int64
	UserID        *int64
	CounterpartID *int64
}

type PrivateChatSessionPageResp struct {
	Rows []*model.PrivateChatSession
	Page *commonmodel.PageResp
}

type PrivateChatSessionUpdateAfterSendReq struct {
	UserID          int64
	CounterpartID   int64
	MessageID       int64
	IncrementUnread bool
}
