package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"

	commonenum "common/pkg/enum"

	contractevent "scheduler/internal/biz/contract/event"
	"scheduler/internal/biz/model"
)

var errEventHandlerNotFound = errors.New("scheduler event handler not found")

type EventHandler interface {
	Handle(ctx context.Context, message *model.Event) error
}

type EventUsecase struct {
	eventHandlers map[commonenum.EventSubject][]EventHandler
}

func NewEventUsecase(eventHandlers map[commonenum.EventSubject][]EventHandler) *EventUsecase {
	return &EventUsecase{eventHandlers: eventHandlers}
}

func (u *EventUsecase) Dispatch(ctx context.Context, message *model.Event) error {
	if message == nil || message.EventID == "" {
		return errors.New("event message is required")
	}
	handlers := u.eventHandlers[message.Subject]
	if len(handlers) == 0 {
		return fmt.Errorf("%w: %s", errEventHandlerNotFound, message.Subject)
	}
	for _, handler := range handlers {
		if handler == nil {
			continue
		}
		if err := handler.Handle(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

func (u *EventUsecase) ConsumerGroups(_ context.Context) []*contractevent.ConsumerGroup {
	group := &contractevent.ConsumerGroup{
		Stream:  commonenum.EventStreamNotifyDeliveries,
		Durable: commonenum.EventConsumerSchedulerNotificationAnnouncement,
	}
	for subject, handlers := range u.eventHandlers {
		if len(handlers) > 0 {
			group.Subjects = append(group.Subjects, subject)
		}
	}
	slices.Sort(group.Subjects)
	return []*contractevent.ConsumerGroup{group}
}
