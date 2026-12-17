package handler

import (
	"context"
	"errors"

	commonproto "common/proto/gen/common/enums/event/v1"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/biz/usecase/channel"
	notifyenum "notify/internal/enum"

	"google.golang.org/protobuf/encoding/protojson"
)

type EmailAnnouncementDeliveryHandler struct {
	announcementRepo repository.NotificationEmailAnnouncementRepo
	emailUsecase     *channel.EmailUsecase
}

func NewEmailAnnouncementDeliveryHandler(
	announcementRepo repository.NotificationEmailAnnouncementRepo,
	emailUsecase *channel.EmailUsecase,
) *EmailAnnouncementDeliveryHandler {
	return &EmailAnnouncementDeliveryHandler{announcementRepo: announcementRepo, emailUsecase: emailUsecase}
}

func (h *EmailAnnouncementDeliveryHandler) Handle(ctx context.Context, req *model.Event) error {
	if req == nil || req.RawPayload == "" {
		return errors.New("event message is required")
	}
	var event commonproto.Event
	if err := protojson.Unmarshal([]byte(req.RawPayload), &event); err != nil {
		return err
	}
	payload := event.GetNotifyEmailAnnouncementDelivery()
	if payload == nil {
		return errors.New("email announcement delivery payload is required")
	}
	if event.GetEventId() == "" || payload.GetEmailAnnouncementId() <= 0 || payload.GetReceiverId() <= 0 {
		return errors.New("email announcement delivery event is invalid")
	}
	announcement, err := h.announcementRepo.Get(ctx, &repository.NotificationEmailAnnouncementReq{ID: new(payload.GetEmailAnnouncementId())})
	if err != nil {
		return err
	}
	if announcement == nil {
		return errors.New("email announcement not found")
	}
	_, err = h.emailUsecase.Send(ctx, &channel.EmailSendReq{
		EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeEmailAnnouncement,
		ReceiverID: new(payload.GetReceiverId()), ToEmail: payload.GetReceiverEmail(),
		Subject: announcement.Subject, Body: announcement.HTMLBody, ContentType: "text/html",
	})
	return err
}
