package event

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	nats "common/pkg/client/nats"
	commonenum "common/pkg/enum"
	commonproto "common/proto/gen/common/enums/event/v1"

	contractevent "scheduler/internal/biz/contract/event"
	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"

	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/encoding/protojson"
)

var _ contractevent.ConsumerRepo = (*ConsumerRepo)(nil)

type ConsumerRepo struct {
	logger        *slog.Logger
	natsClient    *nats.Client
	subscriptions []*nats.Subscription
}

func NewConsumerRepo(logger *slog.Logger, natsClient *nats.Client) contractevent.ConsumerRepo {
	return &ConsumerRepo{logger: logger, natsClient: natsClient}
}

func (r *ConsumerRepo) Consume(ctx context.Context, groups []*contractevent.ConsumerGroup, handler func(context.Context, *model.Event) (*contractevent.MessageHandleResult, error)) error {
	if handler == nil {
		return errors.New("event handler is required")
	}
	for _, group := range groups {
		subscription, err := r.consumeGroup(ctx, group, handler)
		if err != nil {
			return errors.Join(err, r.stopSubscriptions())
		}
		r.subscriptions = append(r.subscriptions, subscription)
	}
	return nil
}

func (r *ConsumerRepo) consumeGroup(
	ctx context.Context,
	group *contractevent.ConsumerGroup,
	handler func(context.Context, *model.Event) (*contractevent.MessageHandleResult, error),
) (*nats.Subscription, error) {
	if group == nil || group.Stream == "" || group.Durable == "" || len(group.Subjects) == 0 {
		return nil, errors.New("event consumer group is invalid")
	}
	stream := commonenum.EventStreamConfigFor(group.Stream)
	if err := r.natsClient.EnsureStream(ctx, nats.StreamSpec{
		Name: stream.Name.String(), Subjects: stream.Subjects, Retention: stream.Retention,
		AllowMsgSchedules: stream.AllowMsgSchedules, AllowMsgTTL: stream.AllowMsgTTL, AllowRollup: stream.AllowRollup,
	}); err != nil {
		return nil, err
	}
	subjects := make([]string, 0, len(group.Subjects))
	for _, subject := range group.Subjects {
		subjects = append(subjects, subject.String())
	}
	return r.natsClient.Consume(ctx, nats.ConsumerSpec{
		Stream: group.Stream.String(), Durable: group.Durable.String(), FilterSubjects: subjects,
		DeliverPolicy: jetstream.DeliverAllPolicy,
	}, func(ctx context.Context, msg *nats.Message) error {
		return r.handleMessage(ctx, msg, handler)
	})
}

func (r *ConsumerRepo) handleMessage(
	ctx context.Context,
	msg *nats.Message,
	handler func(context.Context, *model.Event) (*contractevent.MessageHandleResult, error),
) error {
	if msg == nil {
		return nil
	}
	message, err := r.decodeMessage(msg.Subject, msg.Data)
	if err != nil {
		if r.logger != nil {
			r.logger.ErrorContext(ctx, "discard invalid event message", "subject", msg.Subject, "error", err)
		}
		return msg.Term()
	}
	result, err := handler(ctx, message)
	if err != nil || result == nil {
		return err
	}
	if result.Action == schedulerenum.MessageHandleActionDiscard {
		return msg.Term()
	}
	if result.Action == schedulerenum.MessageHandleActionRetry {
		return msg.NackForRetry()
	}
	return nil
}

func (r *ConsumerRepo) decodeMessage(subject string, payload []byte) (*model.Event, error) {
	var message commonproto.Event
	if err := protojson.Unmarshal(payload, &message); err != nil {
		return nil, fmt.Errorf("decode event: %w", err)
	}
	eventSubject := commonenum.EventSubject(subject)
	if message.GetEventId() == "" {
		return nil, errors.New("event id is required")
	}
	if _, ok := commonenum.EventSubjectMap.ToProto(eventSubject); !ok {
		return nil, fmt.Errorf("unknown event subject: %s", subject)
	}
	if expected, ok := commonenum.EventSubjectMap.ToEnum(message.GetSubject()); !ok || expected != eventSubject {
		return nil, fmt.Errorf("event subject mismatch: subject=%s event_subject=%s", subject, message.GetSubject())
	}
	oneofPayload := message.ProtoReflect().WhichOneof(message.ProtoReflect().Descriptor().Oneofs().ByName("payload"))
	if oneofPayload == nil || int32(oneofPayload.Number()) != int32(message.GetSubject()) {
		return nil, fmt.Errorf("event payload does not match subject: subject=%s", subject)
	}
	return &model.Event{
		EventID: message.GetEventId(), BusinessIdempotencyKey: message.GetBusinessIdempotencyKey(),
		Subject: eventSubject, RawPayload: string(payload),
	}, nil
}

func (r *ConsumerRepo) Stop(context.Context) error {
	return r.stopSubscriptions()
}

func (r *ConsumerRepo) stopSubscriptions() error {
	var stopErr error
	for index := range slices.Backward(r.subscriptions) {
		if err := r.subscriptions[index].Unsubscribe(); err != nil && stopErr == nil {
			stopErr = err
		}
	}
	r.subscriptions = nil
	return stopErr
}
