package task

import (
	"context"
	"fmt"
	"time"

	"scheduler/internal/biz/usecase"

	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonscheduler "common/pkg/scheduler"
	notifyv1 "common/proto/gen/notify/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"

	schedulerenum "scheduler/internal/enum"

	"google.golang.org/protobuf/types/known/durationpb"
)

type NotifyOutboxPublishBatch struct {
	notifyClient   *rpc.NotifyClient
	defaultLimit   int32
	defaultTimeout time.Duration
}

func NewNotifyOutboxPublishBatch(notifyClient *rpc.NotifyClient) *NotifyOutboxPublishBatch {
	return &NotifyOutboxPublishBatch{notifyClient: notifyClient, defaultLimit: 1000, defaultTimeout: time.Minute}
}

func (*NotifyOutboxPublishBatch) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameNotifyOutboxPublishBatch
}

func (*NotifyOutboxPublishBatch) Title() string { return "通知 Outbox 批量投递" }

func (*NotifyOutboxPublishBatch) Description() string {
	return "调用 notify.OutboxService.PublishOutboxEvents 投递待发送 outbox 事件。"
}

func (t *NotifyOutboxPublishBatch) DefaultScheduledTasks() []*usecase.DefaultScheduledTask {
	return []*usecase.DefaultScheduledTask{{
		Title: t.Title(), Description: t.Description(), Enabled: true, CronSpec: constant.CronEveryMinute,
		Payload: commonscheduler.MustMarshalPayload(&schedulerv1.OutboxPublishBatchTaskPayload{Limit: t.defaultLimit}),
		Timeout: 30 * time.Second, MaxAttempts: 1, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteLatest,
	}}
}

func (*NotifyOutboxPublishBatch) DefaultDelayedTasks() []*usecase.DefaultDelayedTask { return nil }

func (t *NotifyOutboxPublishBatch) Execute(ctx context.Context, execution usecase.Execution) (*usecase.Result, error) {
	payload := &schedulerv1.OutboxPublishBatchTaskPayload{}
	if err := commonscheduler.UnmarshalPayload(execution.Payload, payload); err != nil {
		return nil, err
	}
	limit, timeout := t.defaultLimit, t.defaultTimeout
	if payload.GetLimit() > 0 {
		limit = payload.GetLimit()
	}
	if payload.GetPublishTimeout() > 0 {
		timeout = time.Duration(payload.GetPublishTimeout())
	}
	resp, err := t.notifyClient.Outbox.PublishOutboxEvents(ctx, &notifyv1.PublishOutboxEvents_Req{
		Limit: limit, PublishTimeout: durationpb.New(timeout),
	})
	if err != nil {
		return nil, err
	}
	return &usecase.Result{Summary: fmt.Sprintf("claimed=%d published=%d failed=%d skipped=%d", resp.GetClaimed(), resp.GetPublished(), resp.GetFailed(), resp.GetSkipped())}, nil
}
