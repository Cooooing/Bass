package task

import (
	"context"
	"time"

	"scheduler/internal/biz/usecase"
	schedulerenum "scheduler/internal/enum"
)

type SchedulerRefreshDelayedSchedules struct {
	scheduleCoordinator *usecase.DelayedTaskScheduleCoordinator
}

func NewSchedulerRefreshDelayedSchedules(scheduleCoordinator *usecase.DelayedTaskScheduleCoordinator) *SchedulerRefreshDelayedSchedules {
	return &SchedulerRefreshDelayedSchedules{scheduleCoordinator: scheduleCoordinator}
}

func (*SchedulerRefreshDelayedSchedules) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameSchedulerRefreshDelayedSchedules
}

func (*SchedulerRefreshDelayedSchedules) Title() string {
	return "刷新延迟任务调度窗口"
}

func (*SchedulerRefreshDelayedSchedules) Description() string {
	return "定期登记未来时间窗口内的待执行延迟任务到 JetStream。"
}

func (t *SchedulerRefreshDelayedSchedules) DefaultScheduledTasks() []*usecase.DefaultScheduledTask {
	return []*usecase.DefaultScheduledTask{{
		Title: "刷新延迟任务调度窗口", Description: t.Description(), Enabled: true,
		CronSpec: "0 0 * * * ?", Payload: "{}", Timeout: 2 * time.Minute,
		MaxAttempts: 3, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteLatest,
	}}
}

func (*SchedulerRefreshDelayedSchedules) DefaultDelayedTasks() []*usecase.DefaultDelayedTask {
	return nil
}

func (t *SchedulerRefreshDelayedSchedules) Execute(ctx context.Context, _ usecase.Execution) (*usecase.Result, error) {
	if err := t.scheduleCoordinator.EnsureWindow(ctx); err != nil {
		return nil, err
	}
	return &usecase.Result{Summary: "future delayed task schedule window refreshed"}, nil
}
