package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"
)

type DelayedTaskExecutionRecordRepo interface {
	Get(ctx context.Context, req *DelayedTaskExecutionRecordGetReq) (*model.DelayedTaskExecutionRecord, error)
	List(ctx context.Context, req *DelayedTaskExecutionRecordGetReq) ([]*model.DelayedTaskExecutionRecord, error)
	Map(ctx context.Context, req *DelayedTaskExecutionRecordGetReq) (map[int64]*model.DelayedTaskExecutionRecord, error)
	Page(ctx context.Context, req *DelayedTaskExecutionRecordGetReq, page *commonmodel.PageReq) (*DelayedTaskExecutionRecordPageResp, error)
	Count(ctx context.Context, req *DelayedTaskExecutionRecordGetReq) (int, error)
	Exist(ctx context.Context, req *DelayedTaskExecutionRecordGetReq) (bool, error)
	NextPage(ctx context.Context, req *DelayedTaskExecutionRecordNextPageReq) ([]*model.DelayedTaskExecutionRecord, error)
	CreatePending(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*DelayedTaskExecutionRecordCreateResp, error)
	BindLegacyVersion(ctx context.Context, taskID int64, version int64) error
	Claim(ctx context.Context, req *DelayedTaskExecutionRecordClaimReq) (*DelayedTaskExecutionRecordClaimResp, error)
	MarkFinished(ctx context.Context, req *DelayedTaskExecutionRecordMarkFinishedReq) (*model.DelayedTaskExecutionRecord, error)
	MarkCanceled(ctx context.Context, req *DelayedTaskExecutionRecordGetReq, finishedAt time.Time, operatorID int64) (*model.DelayedTaskExecutionRecord, error)
	CancelByBusinessKey(ctx context.Context, req *DelayedTaskExecutionRecordCancelByBusinessKeyReq) ([]*model.DelayedTaskExecutionRecord, error)
}

type DelayedTaskExecutionRecordGetReq struct {
	ID              *int64
	IDs             []int64
	DelayedTaskID   *int64
	IdempotencyKey  *string
	BusinessKey     *string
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

type DelayedTaskExecutionRecordNextPageReq struct {
	Query            *DelayedTaskExecutionRecordGetReq
	AfterScheduledAt *time.Time
	AfterID          int64
	Size             int64
}

type DelayedTaskExecutionRecordPageResp struct {
	Rows []*model.DelayedTaskExecutionRecord
	Page *commonmodel.PageResp
}

type DelayedTaskExecutionRecordCreateResp struct {
	Row      *model.DelayedTaskExecutionRecord
	Created  bool
	Conflict bool
}

type DelayedTaskExecutionRecordClaimReq struct {
	ID        int64
	WorkerID  string
	StartedAt time.Time
}

type DelayedTaskExecutionRecordClaimResp struct {
	Row     *model.DelayedTaskExecutionRecord
	Claimed bool
}

type DelayedTaskExecutionRecordMarkFinishedReq struct {
	ID         int64
	WorkerID   string
	Attempt    int32
	Status     schedulerenum.TaskExecutionStatus
	FinishedAt time.Time
	Duration   time.Duration
	LastError  string
}

type DelayedTaskExecutionRecordCancelByBusinessKeyReq struct {
	BusinessKey          string
	ExceptIdempotencyKey string
	FinishedAt           time.Time
	OperatorID           int64
}
