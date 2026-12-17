package event

import (
	"context"
	"time"

	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"
)

type ScheduledTaskScheduleRepo interface {
	Ensure(ctx context.Context) error
	Schedule(ctx context.Context, req *ScheduledTaskScheduleReq) error
	DeleteVersion(ctx context.Context, taskID, version int64) error
	Publish(ctx context.Context, message *ScheduledTaskScheduleMessage) error
	Consume(ctx context.Context, handler func(context.Context, *ScheduledTaskScheduleMessage) (*MessageHandleResult, error)) error
	Stop(ctx context.Context) error
}

type ScheduledTaskScheduleReq struct {
	ScheduledTask        *model.ScheduledTask
	ScheduledTaskVersion int64
	Subject              string
	Target               string
}
type ScheduledTaskScheduleMessage struct {
	ScheduledTaskID      int64                         `json:"scheduled_task_id"`
	ScheduledTaskVersion int64                         `json:"scheduled_task_version"`
	TriggerType          schedulerenum.TaskTriggerType `json:"trigger_type"`
	ScheduleKey          string                        `json:"schedule_key,omitempty"`
	ScheduledAt          time.Time                     `json:"scheduled_at"`
	Payload              string                        `json:"payload,omitempty"`
	OperatorID           int64                         `json:"operator_id,omitempty"`
	NumDelivered         uint64                        `json:"-"`
	StreamSequence       uint64                        `json:"-"`
	LatestForSubject     bool                          `json:"-"`
}

type MessageHandleResult struct {
	Action schedulerenum.MessageHandleAction
}
