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

type NotificationEmailAnnouncementHandler struct {
	delayedTask *usecase.DelayedTaskUsecase
}

func NewNotificationEmailAnnouncementHandler(delayedTask *usecase.DelayedTaskUsecase) *NotificationEmailAnnouncementHandler {
	return &NotificationEmailAnnouncementHandler{delayedTask: delayedTask}
}

func (h *NotificationEmailAnnouncementHandler) Handle(ctx context.Context, message *model.Event) error {
	if message == nil || message.Subject != commonenum.EventSubjectNotifyEmailAnnouncementSchedule {
		return errors.New("email announcement schedule event is invalid")
	}
	if message.EventID == "" || message.RawPayload == "" {
		return errors.New("email announcement schedule event is incomplete")
	}
	var event commonproto.Event
	if err := protojson.Unmarshal([]byte(message.RawPayload), &event); err != nil {
		return fmt.Errorf("decode email announcement schedule event: %w", err)
	}
	payload := event.GetNotifyEmailAnnouncementSchedule()
	if payload == nil {
		return errors.New("email announcement schedule payload is required")
	}
	if payload.GetEmailAnnouncementId() <= 0 || payload.GetOperatorId() <= 0 || payload.GetScheduledAt() == nil {
		return errors.New("email announcement schedule payload is invalid")
	}
	if err := payload.GetScheduledAt().CheckValid(); err != nil {
		return err
	}
	encoded, err := commonscheduler.MarshalPayload(&schedulerv1.DeliverEmailAnnouncementTaskPayload{EmailAnnouncementId: payload.GetEmailAnnouncementId()})
	if err != nil {
		return err
	}
	record, err := h.delayedTask.ScheduleFromEvent(ctx, &usecase.DelayedTaskScheduleReq{
		HandlerName: schedulerenum.TaskHandlerNameNotifyDeliverEmailAnnouncement,
		Payload:     encoded, ScheduledAt: payload.GetScheduledAt().AsTime(), IdempotencyKey: message.EventID,
		TriggerType: schedulerenum.TaskTriggerTypeSchedule, OperatorID: payload.GetOperatorId(),
	})
	if err != nil {
		return err
	}
	if record == nil {
		return errors.New("scheduler did not create an email announcement execution record")
	}
	return nil
}
