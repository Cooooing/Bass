package usecase

import (
	"context"
	"log/slog"
	"time"

	contractevent "im/internal/biz/contract/event"
	contractrepository "im/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"

	"im/internal/biz/model"
	"im/internal/enum"
)

type GlobalChatUsecase struct {
	log      *slog.Logger
	messages contractrepository.GlobalChatMessageRepo
	mutes    contractrepository.GlobalChatMuteRepo
	events   contractevent.RealtimeEventPublisher
}

func NewGlobalChatUsecase(log *slog.Logger, messages contractrepository.GlobalChatMessageRepo, mutes contractrepository.GlobalChatMuteRepo, events contractevent.RealtimeEventPublisher) *GlobalChatUsecase {
	return &GlobalChatUsecase{log: log, messages: messages, mutes: mutes, events: events}
}

func (u *GlobalChatUsecase) EnsureEventStream(ctx context.Context) error { return u.events.Ensure(ctx) }

func (u *GlobalChatUsecase) Send(ctx context.Context, senderID int64, clientMessageID, content string) (*model.GlobalChatMessage, error) {
	if senderID <= 0 || clientMessageID == "" || content == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	mute, err := u.mutes.Get(ctx, &contractrepository.GlobalChatMuteReq{UserID: &senderID})
	if err != nil {
		return nil, err
	}
	if mute != nil && mute.MutedUntil.After(time.Now()) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	existing, err := u.messages.Get(ctx, &contractrepository.GlobalChatMessageReq{SenderID: new(senderID), ClientMessageID: new(clientMessageID)})
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	message, err := u.messages.Save(ctx, &model.GlobalChatMessage{SenderID: senderID, ClientMessageID: clientMessageID, Content: content, Type: enum.MessageTypeText})
	if err != nil {
		return nil, err
	}
	if err = u.events.PublishGlobalChatMessageCreated(ctx, message); err != nil {
		u.log.WarnContext(ctx, "publish global chat message event failed", "message_id", message.ID, "error", err)
	}
	return message, nil
}

func (u *GlobalChatUsecase) Revoke(ctx context.Context, userID, messageID int64, administrator bool) (*model.GlobalChatMessage, error) {
	message, err := u.messages.Get(ctx, &contractrepository.GlobalChatMessageReq{ID: new(messageID)})
	if err != nil {
		return nil, err
	}
	if message == nil || message.Revoked {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if !administrator && (message.SenderID != userID || message.CreatedAt == nil || time.Since(*message.CreatedAt) > 2*time.Minute) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	return u.messages.Revoke(ctx, messageID, userID)
}

func (u *GlobalChatUsecase) List(ctx context.Context, beforeID int64, page *commonmodel.PageReq) ([]*model.GlobalChatMessage, *commonmodel.PageResp, error) {
	p := commonmodel.NormalizePage(page)
	rows, err := u.messages.Page(ctx, &contractrepository.GlobalChatMessageReq{BeforeID: new(beforeID)}, p)
	if err != nil {
		return nil, nil, err
	}
	return rows.Rows, rows.Page, nil
}

type GlobalChatMuteReq struct {
	OperatorUserID int64
	UserID         int64
	Duration       time.Duration
	Reason         *string
}

func (u *GlobalChatUsecase) Mute(ctx context.Context, req *GlobalChatMuteReq) error {
	if req.OperatorUserID <= 0 || req.UserID <= 0 || req.Duration <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.mutes.Save(ctx, &model.GlobalChatMute{UserID: req.UserID, MutedUntil: time.Now().Add(req.Duration), Reason: req.Reason, OperatorUserID: req.OperatorUserID})
}

func (u *GlobalChatUsecase) Unmute(ctx context.Context, userID int64) error {
	return u.mutes.Delete(ctx, userID)
}
