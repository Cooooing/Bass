package handler

import (
	"context"
	"errors"
	"fmt"

	commonenum "common/pkg/enum"
	commonscheduler "common/pkg/scheduler"
	commonproto "common/proto/gen/common/enums/event/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"

	"scheduler/internal/biz/model"
	"scheduler/internal/biz/usecase"
	schedulerenum "scheduler/internal/enum"

	"google.golang.org/protobuf/encoding/protojson"
)

type NotificationStationAnnouncementHandler struct {
	delayedTask *usecase.DelayedTaskUsecase
}

func NewNotificationStationAnnouncementHandler(delayedTask *usecase.DelayedTaskUsecase) *NotificationStationAnnouncementHandler {
	return &NotificationStationAnnouncementHandler{delayedTask: delayedTask}
}

func (h *NotificationStationAnnouncementHandler) Handle(ctx context.Context, message *model.Event) error {
	if message == nil || message.Subject != commonenum.EventSubjectNotifyStationAnnouncementSchedule {
		return errors.New("station announcement schedule event is invalid")
	}
	if message.EventID == "" || message.RawPayload == "" {
		return errors.New("station announcement schedule event is incomplete")
	}
	var event commonproto.Event
	if err := protojson.Unmarshal([]byte(message.RawPayload), &event); err != nil {
		return fmt.Errorf("decode station announcement schedule event: %w", err)
	}
	payload := event.GetNotifyStationAnnouncementSchedule()
	if payload == nil {
		return errors.New("station announcement schedule payload is required")
	}
	if payload.GetStationAnnouncementId() <= 0 || payload.GetOperatorId() <= 0 || payload.GetScheduledAt() == nil {
		return errors.New("station announcement schedule payload is invalid")
	}
	if err := payload.GetScheduledAt().CheckValid(); err != nil {
		return err
	}
	encoded, err := commonscheduler.MarshalPayload(&schedulerv1.DeliverStationAnnouncementTaskPayload{StationAnnouncementId: payload.GetStationAnnouncementId()})
	if err != nil {
		return err
	}
	record, err := h.delayedTask.ScheduleFromEvent(ctx, &usecase.DelayedTaskScheduleReq{
		HandlerName: schedulerenum.TaskHandlerNameNotifyDeliverStationAnnouncement,
		Payload:     encoded, ScheduledAt: payload.GetScheduledAt().AsTime(), IdempotencyKey: message.EventID,
		TriggerType: schedulerenum.TaskTriggerTypeSchedule, OperatorID: payload.GetOperatorId(),
	})
	if err != nil {
		return err
	}
	if record == nil {
		return errors.New("scheduler did not create a station announcement execution record")
	}
	return nil
}
