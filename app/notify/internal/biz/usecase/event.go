package usecase

import (
	"context"
	"errors"
	"fmt"

	commonenum "common/pkg/enum"

	contractevent "notify/internal/biz/contract/event"
	"notify/internal/biz/model"
)

var errEventHandlerNotFound = errors.New("event handler not found")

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
	streams := []commonenum.EventStream{
		commonenum.EventStreamUser,
		commonenum.EventStreamContent,
		commonenum.EventStreamIM,
		commonenum.EventStreamNotifyDeliveries,
	}
	groups := make([]*contractevent.ConsumerGroup, 0, len(streams))
	for _, stream := range streams {
		config := commonenum.EventStreamConfigFor(stream)
		group := &contractevent.ConsumerGroup{Stream: stream, Durable: commonenum.EventConsumerNotify}
		for _, subject := range config.Subjects {
			enumSubject := commonenum.EventSubject(subject)
			if len(u.eventHandlers[enumSubject]) > 0 {
				group.Subjects = append(group.Subjects, enumSubject)
			}
		}
		if len(group.Subjects) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}
