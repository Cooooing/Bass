package usecase

import (
	utilent "common/pkg/util/ent"
	"context"
	"log/slog"
	"time"

	contractevent "im/internal/biz/contract/event"
	contractrepository "im/internal/biz/contract/repository"
	contractrpc "im/internal/biz/contract/rpc"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"

	"im/internal/biz/model"
	"im/internal/enum"
)

type PrivateChatUsecase struct {
	log       *slog.Logger
	tx        utilent.TxFunc
	sessions  contractrepository.PrivateChatSessionRepo
	messages  contractrepository.PrivateChatMessageRepo
	relations contractrpc.RelationClient
	events    contractevent.RealtimeEventPublisher
}

func NewPrivateChatUsecase(log *slog.Logger, tx utilent.TxFunc, sessions contractrepository.PrivateChatSessionRepo, messages contractrepository.PrivateChatMessageRepo, relations contractrpc.RelationClient, events contractevent.RealtimeEventPublisher) *PrivateChatUsecase {
	return &PrivateChatUsecase{log: log, tx: tx, sessions: sessions, messages: messages, relations: relations, events: events}
}

type PrivateChatSendReq struct {
	SenderID        int64
	ReceiverID      int64
	ClientMessageID string
	Content         string
}

func (u *PrivateChatUsecase) Send(ctx context.Context, req *PrivateChatSendReq) (*model.PrivateChatMessage, error) {
	if req.SenderID <= 0 || req.ReceiverID <= 0 || req.SenderID == req.ReceiverID || req.ClientMessageID == "" || req.Content == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := u.ensureVisible(ctx, req.SenderID, req.ReceiverID); err != nil {
		return nil, err
	}
	var result *model.PrivateChatMessage
	created := false
	err := u.tx(ctx, func(txCtx context.Context) error {
		existing, err := u.messages.Get(txCtx, &contractrepository.PrivateChatMessageReq{SenderID: &req.SenderID, ClientMessageID: &req.ClientMessageID})
		if err != nil {
			return err
		}
		if existing != nil {
			result = existing
			return nil
		}
		for _, item := range [][2]int64{{req.SenderID, req.ReceiverID}, {req.ReceiverID, req.SenderID}} {
			session, err := u.sessions.Get(txCtx, &contractrepository.PrivateChatSessionReq{UserID: &item[0], CounterpartID: &item[1]})
			if err != nil {
				return err
			}
			if session == nil {
				if _, err = u.sessions.Save(txCtx, &model.PrivateChatSession{UserID: item[0], PeerUserID: item[1]}); err != nil {
					return err
				}
			}
		}
		result, err = u.messages.Save(txCtx, &model.PrivateChatMessage{SenderID: req.SenderID, ReceiverID: req.ReceiverID, ClientMessageID: req.ClientMessageID, Content: req.Content, Type: enum.MessageTypeText})
		if err != nil {
			return err
		}
		if err = u.sessions.UpdateAfterSend(txCtx, &contractrepository.PrivateChatSessionUpdateAfterSendReq{UserID: req.SenderID, CounterpartID: req.ReceiverID, MessageID: result.ID}); err != nil {
			return err
		}
		if err = u.sessions.UpdateAfterSend(txCtx, &contractrepository.PrivateChatSessionUpdateAfterSendReq{UserID: req.ReceiverID, CounterpartID: req.SenderID, MessageID: result.ID, IncrementUnread: true}); err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil || result == nil || !created {
		return result, err
	}
	if err = u.events.PublishPrivateChatMessageCreated(ctx, result); err != nil {
		u.log.WarnContext(ctx, "publish private chat message event failed", "message_id", result.ID, "error", err)
	}
	return result, nil
}

func (u *PrivateChatUsecase) Revoke(ctx context.Context, userID, messageID int64) (*model.PrivateChatMessage, error) {
	message, err := u.messages.Get(ctx, &contractrepository.PrivateChatMessageReq{ID: &messageID})
	if err != nil {
		return nil, err
	}
	if message == nil || message.SenderID != userID || message.Revoked || message.CreatedAt == nil || time.Since(*message.CreatedAt) > 2*time.Minute {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err = u.ensureVisible(ctx, userID, message.ReceiverID); err != nil {
		return nil, err
	}
	return u.messages.Revoke(ctx, messageID, userID)
}

func (u *PrivateChatUsecase) ListSessions(ctx context.Context, userID int64, page *commonmodel.PageReq) ([]*model.PrivateChatSession, *commonmodel.PageResp, error) {
	p := commonmodel.NormalizePage(page)
	pageResp, err := u.sessions.Page(ctx, &contractrepository.PrivateChatSessionReq{UserID: &userID}, p)
	if err != nil {
		return nil, nil, err
	}
	rows, total := pageResp.Rows, pageResp.Page.Total
	blocked, err := u.blocked(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	visible := make([]*model.PrivateChatSession, 0, len(rows))
	messageIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if _, found := blocked[row.PeerUserID]; !found {
			visible = append(visible, row)
			if row.LastMessageID != nil {
				messageIDs = append(messageIDs, *row.LastMessageID)
			}
		}
	}
	messages, err := u.messages.Map(ctx, &contractrepository.PrivateChatMessageReq{IDs: messageIDs})
	if err != nil {
		return nil, nil, err
	}
	for _, row := range visible {
		if row.LastMessageID != nil {
			row.LastMessage = messages[*row.LastMessageID]
		}
	}
	return visible, &commonmodel.PageResp{Page: p.Page, Size: p.Size, Total: total}, nil
}

type PrivateChatListMessagesReq struct {
	UserID        int64
	CounterpartID int64
	BeforeID      int64
	Page          *commonmodel.PageReq
}

func (u *PrivateChatUsecase) ListMessages(ctx context.Context, req *PrivateChatListMessagesReq) ([]*model.PrivateChatMessage, *commonmodel.PageResp, error) {
	if err := u.ensureVisible(ctx, req.UserID, req.CounterpartID); err != nil {
		return nil, nil, err
	}
	p := commonmodel.NormalizePage(req.Page)
	pageResp, err := u.messages.Page(ctx, &contractrepository.PrivateChatMessageReq{UserID: &req.UserID, CounterpartID: &req.CounterpartID, BeforeID: &req.BeforeID}, p)
	if err != nil {
		return nil, nil, err
	}
	return pageResp.Rows, pageResp.Page, nil
}

func (u *PrivateChatUsecase) CountUnread(ctx context.Context, userID int64) (uint32, error) {
	if userID <= 0 {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.sessions.CountUnread(ctx, userID)
}

func (u *PrivateChatUsecase) MarkRead(ctx context.Context, userID, peerUserID, messageID int64) error {
	if err := u.ensureVisible(ctx, userID, peerUserID); err != nil {
		return err
	}
	message, err := u.messages.Get(ctx, &contractrepository.PrivateChatMessageReq{ID: &messageID})
	if err != nil {
		return err
	}
	if message == nil || ((message.SenderID != userID || message.ReceiverID != peerUserID) && (message.SenderID != peerUserID || message.ReceiverID != userID)) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_IM_CHAT_SESSION_INVALID)
	}
	return u.sessions.MarkRead(ctx, userID, peerUserID, messageID)
}

func (u *PrivateChatUsecase) SetMuted(ctx context.Context, userID, peerUserID int64, muted bool) error {
	if err := u.ensureVisible(ctx, userID, peerUserID); err != nil {
		return err
	}
	return u.sessions.SetMuted(ctx, userID, peerUserID, muted)
}
func (u *PrivateChatUsecase) SetPinned(ctx context.Context, userID, peerUserID int64, pinned bool) error {
	if err := u.ensureVisible(ctx, userID, peerUserID); err != nil {
		return err
	}
	return u.sessions.SetPinned(ctx, userID, peerUserID, pinned)
}

func (u *PrivateChatUsecase) ensureVisible(ctx context.Context, userID, peerUserID int64) error {
	blocked, err := u.blocked(ctx, userID)
	if err != nil {
		return err
	}
	if _, found := blocked[peerUserID]; found {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	return nil
}
func (u *PrivateChatUsecase) blocked(ctx context.Context, userID int64) (map[int64]struct{}, error) {
	rows, err := u.relations.BlockedCounterparts(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]struct{}, len(rows))
	for _, id := range rows {
		result[id] = struct{}{}
	}
	return result, nil
}
