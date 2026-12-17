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

type StationAnnouncementDeliveryHandler struct {
	announcementRepo repository.NotificationStationAnnouncementRepo
	stationUsecase   *channel.StationUsecase
}

func NewStationAnnouncementDeliveryHandler(
	announcementRepo repository.NotificationStationAnnouncementRepo,
	stationUsecase *channel.StationUsecase,
) *StationAnnouncementDeliveryHandler {
	return &StationAnnouncementDeliveryHandler{announcementRepo: announcementRepo, stationUsecase: stationUsecase}
}

func (h *StationAnnouncementDeliveryHandler) Handle(ctx context.Context, req *model.Event) error {
	if req == nil || req.RawPayload == "" {
		return errors.New("event message is required")
	}
	var event commonproto.Event
	if err := protojson.Unmarshal([]byte(req.RawPayload), &event); err != nil {
		return err
	}
	payload := event.GetNotifyStationAnnouncementDelivery()
	if payload == nil {
		return errors.New("station announcement delivery payload is required")
	}
	if event.GetEventId() == "" || payload.GetStationAnnouncementId() <= 0 || payload.GetReceiverId() <= 0 {
		return errors.New("station announcement delivery event is invalid")
	}
	announcement, err := h.announcementRepo.Get(ctx, &repository.NotificationStationAnnouncementReq{ID: new(payload.GetStationAnnouncementId())})
	if err != nil {
		return err
	}
	if announcement == nil {
		return errors.New("station announcement not found")
	}
	_, err = h.stationUsecase.Send(ctx, &channel.StationSendReq{
		EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeStationAnnouncement,
		ReceiverID: payload.GetReceiverId(), Title: announcement.Title, Content: announcement.Content,
	})
	return err
}
