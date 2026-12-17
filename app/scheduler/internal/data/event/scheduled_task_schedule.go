package event

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	contractevent "scheduler/internal/biz/contract/event"

	nats "common/pkg/client/nats"
	commonenum "common/pkg/enum"

	"scheduler/internal/config"
	schedulerenum "scheduler/internal/enum"

	"github.com/google/uuid"

	"github.com/nats-io/nats.go/jetstream"
)

type ScheduledTaskScheduleRepo struct {
	logger          *slog.Logger
	natsClient      *nats.Client
	js              jetstream.JetStream
	streamName      string
	executeSubject  string
	consumerDurable string
	scheduleTTL     time.Duration
	subscription    *nats.Subscription
}

func NewScheduledTaskScheduleRepo(
	logger *slog.Logger,
	natsClient *nats.Client,
	conf *config.Bootstrap,
) (contractevent.ScheduledTaskScheduleRepo, error) {
	if conf == nil || conf.GetBusiness() == nil {
		return nil, fmt.Errorf("scheduler business config is required")
	}
	scheduleTTL := 10 * 365 * 24 * time.Hour
	if conf != nil && conf.GetBusiness() != nil && conf.GetBusiness().GetScheduleTtl() != nil && conf.GetBusiness().GetScheduleTtl().AsDuration() > 0 {
		scheduleTTL = conf.GetBusiness().GetScheduleTtl().AsDuration()
	}
	stream := commonenum.EventStreamConfigFor(commonenum.EventStreamSchedulerTasks)
	return &ScheduledTaskScheduleRepo{
		logger:          logger,
		natsClient:      natsClient,
		js:              natsClient.JetStream(),
		streamName:      stream.Name.String(),
		executeSubject:  commonenum.SchedulerScheduledTaskExecuteSubject,
		consumerDurable: commonenum.EventConsumerSchedulerScheduledTask.String(),
		scheduleTTL:     scheduleTTL,
	}, nil
}

func (r *ScheduledTaskScheduleRepo) Ensure(ctx context.Context) error {
	stream := commonenum.EventStreamConfigFor(commonenum.EventStreamSchedulerTasks)
	return r.natsClient.EnsureStream(ctx, nats.StreamSpec{
		Name:              stream.Name.String(),
		Subjects:          stream.Subjects,
		Retention:         stream.Retention,
		DuplicateWindow:   stream.DuplicateWindow,
		AllowMsgSchedules: stream.AllowMsgSchedules,
		AllowMsgTTL:       stream.AllowMsgTTL,
		AllowRollup:       stream.AllowRollup,
	})
}
func (r *ScheduledTaskScheduleRepo) Schedule(ctx context.Context, req *contractevent.ScheduledTaskScheduleReq) error {
	if req == nil || req.ScheduledTask == nil || req.Subject == "" || req.Target == "" {
		return fmt.Errorf("scheduled task schedule request is invalid")
	}
	if err := r.Ensure(ctx); err != nil {
		return err
	}
	stream, err := r.js.Stream(ctx, r.streamName)
	if err != nil {
		return err
	}
	body, err := json.Marshal(contractevent.ScheduledTaskScheduleMessage{
		ScheduledTaskID:      req.ScheduledTask.ID,
		ScheduledTaskVersion: req.ScheduledTaskVersion,
		TriggerType:          schedulerenum.TaskTriggerTypeSchedule,
	})
	if err != nil {
		return err
	}
	target := fmt.Sprintf("%s.%d", req.Target, req.ScheduledTask.ID)
	// Keep each configuration version on its own subject; consumers skip messages from old versions.
	versionSubject := fmt.Sprintf("%s.v%d", req.Subject, req.ScheduledTaskVersion)
	current, getErr := stream.GetLastMsgForSubject(ctx, versionSubject)
	if getErr != nil && !errors.Is(getErr, jetstream.ErrMsgNotFound) {
		return getErr
	}
	if current != nil && bytes.Equal(current.Data, body) &&
		current.Header.Get(jetstream.ScheduleHeader) == req.ScheduledTask.CronSpec &&
		current.Header.Get(jetstream.ScheduleTargetHeader) == target {
		return nil
	}
	_, err = r.js.Publish(ctx, versionSubject, body,
		jetstream.WithMsgID(fmt.Sprintf("scheduled-task:%d:%d", req.ScheduledTask.ID, req.ScheduledTaskVersion)),
		jetstream.WithScheduleCron(req.ScheduledTask.CronSpec),
		jetstream.WithScheduleTarget(target),
		jetstream.WithScheduleTTL(r.scheduleTTL),
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *ScheduledTaskScheduleRepo) DeleteVersion(ctx context.Context, taskID, version int64) error {
	if taskID <= 0 || version <= 0 {
		return fmt.Errorf("scheduled task ID and version are required")
	}
	stream, err := r.js.Stream(ctx, r.streamName)
	if err != nil {
		return err
	}
	subject := fmt.Sprintf("%s.%d.v%d", commonenum.SchedulerScheduledTaskScheduleSubjectPrefix, taskID, version)
	return stream.Purge(ctx, jetstream.WithPurgeSubject(subject))
}

func (r *ScheduledTaskScheduleRepo) Publish(ctx context.Context, message *contractevent.ScheduledTaskScheduleMessage) error {
	if message == nil || message.ScheduledTaskID <= 0 || message.ScheduledTaskVersion <= 0 || message.ScheduleKey == "" || message.ScheduledAt.IsZero() {
		return fmt.Errorf("scheduled task execution message is invalid")
	}
	if err := r.Ensure(ctx); err != nil {
		return err
	}
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	subject := fmt.Sprintf("%s.%d", r.executeSubject, message.ScheduledTaskID)
	_, err = r.js.Publish(ctx, subject, body, jetstream.WithMsgID("scheduled-task-trigger:"+message.ScheduleKey))
	return err
}

func (r *ScheduledTaskScheduleRepo) Consume(ctx context.Context, handler func(context.Context, *contractevent.ScheduledTaskScheduleMessage) (*contractevent.MessageHandleResult, error)) error {
	if err := r.Ensure(ctx); err != nil {
		return err
	}
	subscription, err := r.natsClient.Consume(ctx, nats.ConsumerSpec{
		Stream:        r.streamName,
		Durable:       r.consumerDurable,
		FilterSubject: r.executeSubject + ".>",
		DeliverPolicy: jetstream.DeliverAllPolicy,
	}, func(ctx context.Context, msg *nats.Message) error {
		return r.handleScheduledTaskMessage(ctx, msg, handler)
	})
	if err != nil {
		return err
	}
	r.subscription = subscription
	return nil
}

func (r *ScheduledTaskScheduleRepo) handleScheduledTaskMessage(
	ctx context.Context,
	msg *nats.Message,
	handler func(context.Context, *contractevent.ScheduledTaskScheduleMessage) (*contractevent.MessageHandleResult, error),
) error {
	payload, err := r.decodeScheduledTaskMessage(ctx, msg)
	if err != nil {
		return err
	}
	result, err := handler(ctx, payload)
	if err != nil {
		r.logger.WarnContext(
			ctx,
			"定时任务消息处理失败",
			"error", err,
			"scheduled_task_id", payload.ScheduledTaskID,
			"schedule_key", payload.ScheduleKey,
		)
		return err
	}
	if result == nil || result.Action == schedulerenum.MessageHandleActionComplete {
		return nil
	}
	if result.Action == schedulerenum.MessageHandleActionRetry {
		return msg.NackForRetry()
	}
	if result.Action == schedulerenum.MessageHandleActionDiscard {
		return msg.Term()
	}
	return nil
}

func (r *ScheduledTaskScheduleRepo) decodeScheduledTaskMessage(
	ctx context.Context,
	msg *nats.Message,
) (*contractevent.ScheduledTaskScheduleMessage, error) {
	payload := &contractevent.ScheduledTaskScheduleMessage{}
	if err := json.Unmarshal(msg.Data, payload); err != nil {
		r.logger.ErrorContext(ctx, "discard malformed scheduled task message", "subject", msg.Subject, "error", err)
		return nil, msg.Term()
	}
	if payload.ScheduledTaskID <= 0 || payload.ScheduledTaskVersion <= 0 {
		r.logger.ErrorContext(ctx, "discard scheduled task message with invalid identity", "subject", msg.Subject, "task_id", payload.ScheduledTaskID, "version", payload.ScheduledTaskVersion)
		return nil, msg.Term()
	}
	if meta := msg.Metadata; meta != nil {
		if payload.ScheduleKey == "" {
			payload.ScheduleKey = uuid.NewSHA1(
				uuid.NameSpaceOID,
				[]byte(fmt.Sprintf("%s:%d", meta.Stream, meta.Sequence)),
			).String()
		}
		if payload.ScheduledAt.IsZero() {
			payload.ScheduledAt = meta.Timestamp.Truncate(time.Second)
		}
		payload.NumDelivered = meta.NumDelivered
		payload.StreamSequence = meta.Sequence
		stream, err := r.js.Stream(ctx, r.streamName)
		if err != nil {
			return nil, fmt.Errorf("get scheduler stream for latest message check: %w", err)
		}
		last, err := stream.GetLastMsgForSubject(ctx, msg.Subject)
		if err != nil {
			return nil, fmt.Errorf("get latest scheduled task message: %w", err)
		}
		payload.LatestForSubject = last != nil && last.Sequence == meta.Sequence
	}
	if payload.ScheduledAt.IsZero() {
		payload.ScheduledAt = time.Now().Truncate(time.Second)
	}
	return payload, nil
}

func (r *ScheduledTaskScheduleRepo) Stop(ctx context.Context) error {
	if r.subscription != nil {
		if err := r.subscription.Unsubscribe(); err != nil {
			return err
		}
		r.subscription = nil
	}
	return nil
}
