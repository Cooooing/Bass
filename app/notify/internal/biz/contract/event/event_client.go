package event

import "context"

type EventClientMessage struct {
	EventID string
	Subject string
	Payload string
	Headers map[string]string
}

type EventClient interface {
	Ensure(context.Context) error
	Publish(ctx context.Context, message *EventClientMessage) error
}
