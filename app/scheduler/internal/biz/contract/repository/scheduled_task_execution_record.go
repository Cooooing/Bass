package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"
)

type ScheduledTaskExecutionRecordRepo interface {
	Get(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq) (*model.ScheduledTaskExecutionRecord, error)
	List(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq) ([]*model.ScheduledTaskExecutionRecord, error)
	Map(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq) (map[int64]*model.ScheduledTaskExecutionRecord, error)
	Page(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq, page *commonmodel.PageReq) (*ScheduledTaskExecutionRecordPageResp, error)
	Count(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq) (int, error)
	Exist(ctx context.Context, req *ScheduledTaskExecutionRecordGetReq) (bool, error)
	HasRunning(ctx context.Context, req *ScheduledTaskExecutionRecordHasRunningReq) (bool, error)
	Create(ctx context.Context, req *ScheduledTaskExecutionRecordCreateReq) (*ScheduledTaskExecutionRecordCreateResp, error)
	BindLegacyVersion(ctx context.Context, taskID int64, version int64) error
	Claim(ctx context.Context, req *ScheduledTaskExecutionRecordClaimReq) (*ScheduledTaskExecutionRecordClaimResp, error)
	MarkFinished(ctx context.Context, req *ScheduledTaskExecutionRecordMarkFinishedReq) (*ScheduledTaskExecutionRecordMarkFinishedResp, error)
	MarkDispatchFailed(ctx context.Context, id int64, finishedAt time.Time, reason string) error
	MarkCanceled(ctx context.Context, id int64, finishedAt time.Time, operatorID int64) (*model.ScheduledTaskExecutionRecord, error)
}
type ScheduledTaskExecutionRecordGetReq struct {
	ID              *int64
	IDs             []int64
	ScheduledTaskID *int64
	ScheduledAt     *time.Time
	ScheduleKey     *string
	Status          *schedulerenum.TaskExecutionStatus
	TriggerType     *schedulerenum.TaskTriggerType
	ScheduledAtFrom *time.Time
	ScheduledAtTo   *time.Time
	StartedAtFrom   *time.Time
	StartedAtTo     *time.Time
	FinishedAtFrom  *time.Time
	FinishedAtTo    *time.Time
	DurationMsFrom  *int64
	DurationMsTo    *int64
}

type ScheduledTaskExecutionRecordPageResp struct {
	Rows []*model.ScheduledTaskExecutionRecord
	Page *commonmodel.PageResp
}

type ScheduledTaskExecutionRecordHasRunningReq struct {
	ScheduledTaskID int64
}

type ScheduledTaskExecutionRecordCreateReq struct {
	Record *model.ScheduledTaskExecutionRecord
	Status schedulerenum.TaskExecutionStatus
}

type ScheduledTaskExecutionRecordCreateResp struct {
	Row      *model.ScheduledTaskExecutionRecord
	Created  bool
	Conflict bool
}

type ScheduledTaskExecutionRecordClaimReq struct {
	ID        int64
	WorkerID  string
	StartedAt time.Time
}

type ScheduledTaskExecutionRecordClaimResp struct {
	Row     *model.ScheduledTaskExecutionRecord
	Claimed bool
}

type ScheduledTaskExecutionRecordMarkFinishedReq struct {
	ID         int64
	WorkerID   string
	Attempt    int32
	Status     schedulerenum.TaskExecutionStatus
	FinishedAt time.Time
	Duration   time.Duration
	LastError  string
}

type ScheduledTaskExecutionRecordMarkFinishedResp struct {
	Row     *model.ScheduledTaskExecutionRecord
	Updated bool
}
