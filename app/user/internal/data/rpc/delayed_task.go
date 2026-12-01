package rpc

import (
	"common/pkg/client/rpc"
	commonscheduler "common/pkg/scheduler"
	schedulerv1enum "common/proto/gen/scheduler/enum/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"
	"context"
	"errors"
	"time"

	contractrpc "user/internal/biz/contract/rpc"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type DelayedTaskClient struct{ schedulerClient *rpc.SchedulerClient }

func NewDelayedTaskClient(
	schedulerClient *rpc.SchedulerClient,
) contractrpc.DelayedTaskClient {
	return &DelayedTaskClient{
		schedulerClient: schedulerClient,
	}
}

func (c *DelayedTaskClient) RegisterUnbanAccounts(ctx context.Context, userID int64, executeAt *time.Time) error {
	if executeAt == nil {
		return errors.New("delayed task execute_at is required")
	}
	payload, err := commonscheduler.MarshalPayload(&schedulerv1.UnbanAccountsTaskPayload{UserIds: []int64{userID}})
	if err != nil {
		return err
	}
	_, err = c.schedulerClient.DelayedTask.ScheduleSchedulerDelayedTask(ctx, &schedulerv1.ScheduleSchedulerDelayedTask_Req{
		HandlerName: schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_USER_UNBAN_ACCOUNTS,
		Payload:     payload,
		ScheduledAt: timestamppb.New(*executeAt),
	})
	return err
}
