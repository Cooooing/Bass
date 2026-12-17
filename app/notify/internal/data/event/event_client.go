package event

import (
	"context"
	"fmt"

	nats "common/pkg/client/nats"
	commonenum "common/pkg/enum"

	contractevent "notify/internal/biz/contract/event"
)

var _ contractevent.EventClient = (*EventClient)(nil)

type EventClient struct {
	natsClient *nats.Client
}

func NewEventClient(natsClient *nats.Client) contractevent.EventClient {
	return &EventClient{natsClient: natsClient}
}

func (c *EventClient) Ensure(ctx context.Context) error {
	stream := commonenum.EventStreamConfigFor(commonenum.EventStreamNotifyDeliveries)
	return c.natsClient.EnsureStream(ctx, nats.StreamSpec{
		Name: stream.Name.String(), Subjects: stream.Subjects, Retention: stream.Retention,
		AllowMsgSchedules: stream.AllowMsgSchedules, AllowMsgTTL: stream.AllowMsgTTL, AllowRollup: stream.AllowRollup,
	})
}

func (c *EventClient) Publish(ctx context.Context, message *contractevent.EventClientMessage) error {
	if message == nil || message.EventID == "" || message.Subject == "" {
		return fmt.Errorf("event message, event id, and subject are required")
	}
	_, err := c.natsClient.JSPublish(ctx, message.Subject, &nats.Message{
		ID: message.EventID, Subject: message.Subject, Data: []byte(message.Payload), Header: message.Headers,
	})
	return err
}
