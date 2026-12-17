package channel

import (
	"context"
	"fmt"
	"time"

	nats "common/pkg/client/nats"
	commonenum "common/pkg/enum"
	commonevent "common/proto/gen/common/enums/event/v1"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"

	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StationUsecase struct {
	log                *slog.Logger
	stationMessageRepo contractrepository.NotificationStationMessageRepo
	publisher          *nats.Client
}

func NewStationUsecase(
	log *slog.Logger,
	stationMessageRepo contractrepository.NotificationStationMessageRepo,
	publisher *nats.Client,
) *StationUsecase {
	return &StationUsecase{
		log:                log,
		stationMessageRepo: stationMessageRepo,
		publisher:          publisher,
	}
}

type StationProcessReq struct {
	NotificationContext *model.NotificationContext
	Rule                *model.NotificationRule
	AccountsByUserID    map[int64]*model.UserAccount
}

type StationSendReq struct {
	EventID          string
	NotificationType notifyenum.NotificationType
	ReceiverID       int64
	BusinessKey      *string
	Title            string
	Content          string
}

func (u *StationUsecase) Send(ctx context.Context, req *StationSendReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	message, err := u.stationMessageRepo.Save(ctx, &model.NotificationStationMessage{
		EventID:          req.EventID,
		NotificationType: req.NotificationType,
		ReceiverID:       req.ReceiverID,
		BusinessKey:      req.BusinessKey,
		Title:            req.Title,
		Content:          req.Content,
		Status:           notifyenum.NotificationChannelStatusSucceeded,
	})
	if err != nil {
		return notifyenum.NotificationChannelStatusInternalError, err
	}
	if message == nil {
		message, err = u.stationMessageRepo.Get(ctx, &contractrepository.NotificationStationMessageReq{EventID: &req.EventID, ReceiverID: &req.ReceiverID})
		if err != nil {
			return notifyenum.NotificationChannelStatusInternalError, err
		}
		if message == nil {
			if req.BusinessKey != nil {
				return notifyenum.NotificationChannelStatusSucceeded, nil
			}
			return notifyenum.NotificationChannelStatusInternalError, fmt.Errorf("station message was not found after duplicate save")
		}
	}
	if err := u.publishStationMessagesCreated(ctx, req.EventID, message.ID, []int64{req.ReceiverID}); err != nil {
		return notifyenum.NotificationChannelStatusInternalError, err
	}
	return notifyenum.NotificationChannelStatusSucceeded, nil
}

func (u *StationUsecase) Process(ctx context.Context, req *StationProcessReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil || req.NotificationContext == nil || req.Rule == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	notificationContext := req.NotificationContext
	rule := req.Rule
	if rule.StationTemplate == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	seen := make(map[int64]struct{}, len(notificationContext.Recipients))
	status := notifyenum.NotificationChannelStatusSkipped
	for _, recipient := range notificationContext.Recipients {
		if recipient == nil || recipient.UserID == 0 {
			continue
		}
		if _, ok := seen[recipient.UserID]; ok {
			continue
		}
		seen[recipient.UserID] = struct{}{}
		rendered, err := rule.StationTemplate.Render(ctx, notificationContext.TemplateData)
		if err != nil {
			u.log.WarnContext(ctx, "render station notification failed", "event_id", notificationContext.EventID, "receiver_id", recipient.UserID, "error", err)
			continue
		}
		itemStatus, err := u.Send(ctx, &StationSendReq{
			EventID:          notificationContext.EventID,
			NotificationType: notificationContext.NotificationType,
			ReceiverID:       recipient.UserID,
			BusinessKey:      notificationContext.BusinessKey,
			Title:            rendered.Title,
			Content:          rendered.Content,
		})
		if err != nil {
			return itemStatus, err
		}
		status = status.Merge(itemStatus)
	}
	return status, nil
}

func (u *StationUsecase) publishStationMessagesCreated(ctx context.Context, eventID string, notificationID int64, receiverIDs []int64) error {
	if u.publisher == nil || eventID == "" || notificationID <= 0 || len(receiverIDs) == 0 {
		return nil
	}
	event := &commonevent.Event{
		EventId:   eventID,
		Subject:   commonevent.EventSubject_EVENT_SUBJECT_NOTIFY_STATION_MESSAGES_CREATED,
		Timestamp: timestamppb.New(time.Now()),
		Payload: &commonevent.Event_NotifyStationMessagesCreated{
			NotifyStationMessagesCreated: &commonevent.NotifyStationMessagesCreatedPayload{
				NotificationId: notificationID,
				ReceiverIds:    receiverIDs,
			},
		},
	}
	data, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(event)
	if err != nil {
		return err
	}
	return u.publisher.Publish(ctx, commonenum.EventSubjectNotifyStationMessagesCreated.String(), &nats.Message{Data: data})
}
