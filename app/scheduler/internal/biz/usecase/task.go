package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	contractevent "scheduler/internal/biz/contract/event"
	"scheduler/internal/config"
	schedulerenum "scheduler/internal/enum"
)

// TaskExecutionPolicy 是定时任务和延迟任务共用的执行次数、失败状态及消息重投策略。
type TaskExecutionPolicy struct {
	conf *config.Bootstrap
}

func NewTaskExecutionPolicy(conf *config.Bootstrap) *TaskExecutionPolicy {
	return &TaskExecutionPolicy{conf: conf}
}

// ResolveMaxAttempts 在任务未配置次数时应用 Scheduler 的默认上限。
func (p *TaskExecutionPolicy) ResolveMaxAttempts(configured int32) (int32, error) {
	if configured > 0 {
		return configured, nil
	}
	if p.conf != nil && p.conf.GetBusiness() != nil && p.conf.GetBusiness().GetDefaultMaxAttempts() > 0 {
		return p.conf.GetBusiness().GetDefaultMaxAttempts(), nil
	}
	return 0, fmt.Errorf("scheduler business.default_max_attempts must be positive when task max_attempts is not set")
}

// RetryMessage 将尚未完成的执行交回 JetStream；业务 attempts 仍只由执行记录计数。
func (*TaskExecutionPolicy) RetryMessage() *contractevent.MessageHandleResult {
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry}
}

// Outcome 将本次执行错误映射为持久状态；是否重投由 RetryMessage 统一决定。
func (*TaskExecutionPolicy) Outcome(ctxErr, taskErr error, attempt, maxAttempts int32) (schedulerenum.TaskExecutionStatus, string) {
	switch {
	case errors.Is(ctxErr, context.Canceled):
		return schedulerenum.TaskExecutionStatusCanceled, ctxErr.Error()
	case errors.Is(ctxErr, context.DeadlineExceeded):
		if attempt < maxAttempts {
			return schedulerenum.TaskExecutionStatusRetryPending, ctxErr.Error()
		}
		return schedulerenum.TaskExecutionStatusTimeout, ctxErr.Error()
	case taskErr != nil:
		if attempt < maxAttempts {
			return schedulerenum.TaskExecutionStatusRetryPending, taskErr.Error()
		}
		return schedulerenum.TaskExecutionStatusFailed, taskErr.Error()
	default:
		return schedulerenum.TaskExecutionStatusSuccess, ""
	}
}

type Execution struct {
	Payload     string
	ScheduledAt time.Time
}

type Result struct {
	Summary string
}

type Task interface {
	HandlerName() schedulerenum.TaskHandlerName
	Title() string
	Description() string
	DefaultScheduledTasks() []*DefaultScheduledTask
	DefaultDelayedTasks() []*DefaultDelayedTask
	Execute(ctx context.Context, execution Execution) (*Result, error)
}

type DefaultScheduledTask struct {
	Title         string
	Description   string
	Enabled       bool
	CronSpec      string
	Payload       string
	Timeout       time.Duration
	StaleAfter    *time.Duration
	MaxAttempts   int32
	MisfirePolicy schedulerenum.TaskMisfirePolicy
	AllowOverlap  bool
}

type DefaultDelayedTask struct {
	Title         string
	Description   string
	Enabled       bool
	Timeout       time.Duration
	StaleAfter    *time.Duration
	MaxAttempts   int32
	MisfirePolicy schedulerenum.TaskMisfirePolicy
}
