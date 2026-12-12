package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"strings"
	"time"

	contractrepository "scheduler/internal/biz/contract/repository"

	"scheduler/internal/biz/model"
	"scheduler/internal/data/gen"
	"scheduler/internal/data/gen/delayedtaskexecutionrecord"
	schedulerenum "scheduler/internal/enum"
)

type DelayedTaskExecutionRecordRepo struct {
	db *gen.Client
}

func NewDelayedTaskExecutionRecordRepo(
	db *gen.Client,
) contractrepository.DelayedTaskExecutionRecordRepo {
	return &DelayedTaskExecutionRecordRepo{db: db}
}

func (r *DelayedTaskExecutionRecordRepo) Get(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq) (*model.DelayedTaskExecutionRecord, error) {
	row, err := r.getQuery(r.getClient(ctx).DelayedTaskExecutionRecord.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *DelayedTaskExecutionRecordRepo) List(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq) ([]*model.DelayedTaskExecutionRecord, error) {
	rows, err := r.getQuery(r.getClient(ctx).DelayedTaskExecutionRecord.Query(), req).Order(delayedtaskexecutionrecord.ByScheduledAt()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTaskExecutionRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *DelayedTaskExecutionRecordRepo) Map(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq) (map[int64]*model.DelayedTaskExecutionRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.DelayedTaskExecutionRecord, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *DelayedTaskExecutionRecordRepo) Page(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq, pageReq *commonmodel.PageReq) (*contractrepository.DelayedTaskExecutionRecordPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).DelayedTaskExecutionRecord.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(delayedtaskexecutionrecord.FieldCreatedAt)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTaskExecutionRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.DelayedTaskExecutionRecordPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *DelayedTaskExecutionRecordRepo) Count(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq) (int, error) {
	return r.getQuery(r.getClient(ctx).DelayedTaskExecutionRecord.Query(), req).Count(ctx)
}

func (r *DelayedTaskExecutionRecordRepo) Exist(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).DelayedTaskExecutionRecord.Query(), req).Exist(ctx)
}

func (r *DelayedTaskExecutionRecordRepo) CreatePending(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*contractrepository.DelayedTaskExecutionRecordCreateResp, error) {
	staleAfterSeconds := record.StaleAfterSeconds()
	created, err := r.getClient(ctx).DelayedTaskExecutionRecord.Create().
		SetDelayedTaskID(record.DelayedTaskID).
		SetDelayedTaskVersion(record.DelayedTaskVersion).
		SetIdempotencyKey(record.IdempotencyKey).
		SetBusinessKey(record.BusinessKey).
		SetTriggerType(delayedtaskexecutionrecord.TriggerType(record.TriggerType)).
		SetScheduleKey(record.ScheduleKey).
		SetScheduledAt(record.ScheduledAt).
		SetStatus(delayedtaskexecutionrecord.Status(record.Status)).
		SetAttempt(record.Attempt).
		SetMaxAttempts(record.MaxAttempts).
		SetTimeoutSeconds(record.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMisfirePolicy(delayedtaskexecutionrecord.MisfirePolicy(record.MisfirePolicy)).
		SetWorkerID(record.WorkerID).
		SetPayload(record.Payload).
		SetLastError(record.LastError).
		SetTraceID(record.TraceID).
		SetOperatorID(record.OperatorID).
		SetCanceledByID(record.CanceledByID).
		Save(ctx)
	if gen.IsConstraintError(err) && strings.Contains(err.Error(), "scheduler_delayed_task_execution_records_idempotency_unique") {
		existing, getErr := r.Get(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{IdempotencyKey: &record.IdempotencyKey})
		return &contractrepository.DelayedTaskExecutionRecordCreateResp{Row: existing, Conflict: true}, getErr
	}
	if err != nil {
		return nil, err
	}
	return &contractrepository.DelayedTaskExecutionRecordCreateResp{Row: r.model(created), Created: true}, nil
}

func (r *DelayedTaskExecutionRecordRepo) Claim(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordClaimReq) (*contractrepository.DelayedTaskExecutionRecordClaimResp, error) {
	affected, err := r.getClient(ctx).DelayedTaskExecutionRecord.Update().
		Where(
			delayedtaskexecutionrecord.ID(req.ID),
			delayedtaskexecutionrecord.StatusIn(
				delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending),
				delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRetryPending),
				delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning),
			),
		).
		SetStatus(delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning)).
		SetStartedAt(req.StartedAt).
		ClearFinishedAt().
		ClearDurationMs().
		SetWorkerID(req.WorkerID).
		SetLastError("").
		AddAttempt(1).
		Save(ctx)
	if err != nil || affected == 0 {
		return &contractrepository.DelayedTaskExecutionRecordClaimResp{}, err
	}
	row, err := r.Get(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{ID: &req.ID})
	if err != nil {
		return nil, err
	}
	return &contractrepository.DelayedTaskExecutionRecordClaimResp{Row: row, Claimed: true}, nil
}

func (r *DelayedTaskExecutionRecordRepo) MarkFinished(ctx context.Context, req *contractrepository.DelayedTaskExecutionRecordMarkFinishedReq) (*model.DelayedTaskExecutionRecord, error) {
	row, err := r.getClient(ctx).DelayedTaskExecutionRecord.UpdateOneID(req.ID).
		Where(
			delayedtaskexecutionrecord.StatusEQ(delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning)),
			delayedtaskexecutionrecord.WorkerIDEQ(req.WorkerID),
			delayedtaskexecutionrecord.AttemptEQ(req.Attempt),
		).
		SetStatus(delayedtaskexecutionrecord.Status(req.Status)).
		SetFinishedAt(req.FinishedAt).
		SetDurationMs(req.Duration.Milliseconds()).
		SetLastError(req.LastError).
		Save(ctx)
	if gen.IsNotFound(err) {
		return r.Get(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{ID: &req.ID})
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *DelayedTaskExecutionRecordRepo) MarkCanceled(
	ctx context.Context,
	req *contractrepository.DelayedTaskExecutionRecordGetReq,
	finishedAt time.Time,
	operatorID int64,
) (*model.DelayedTaskExecutionRecord, error) {
	row, err := r.Get(ctx, req)
	if err != nil || row == nil {
		return row, err
	}
	updated, err := r.getClient(ctx).DelayedTaskExecutionRecord.UpdateOneID(row.ID).
		Where(delayedtaskexecutionrecord.StatusIn(
			delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending),
			delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning),
			delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRetryPending),
		)).
		SetStatus(delayedtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusCanceled)).
		SetFinishedAt(finishedAt).
		SetCanceledByID(operatorID).
		SetLastError("scheduler delayed execution canceled").
		Save(ctx)
	if gen.IsNotFound(err) {
		return row, nil
	}
	if err != nil {
		return nil, err
	}
	return r.model(updated), nil
}

func (r *DelayedTaskExecutionRecordRepo) CancelByBusinessKey(ctx context.Context, businessKey string, finishedAt time.Time, operatorID int64) ([]*model.DelayedTaskExecutionRecord, error) {
	if strings.TrimSpace(businessKey) == "" {
		return nil, nil
	}
	rows, err := r.List(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{BusinessKey: new(businessKey)})
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTaskExecutionRecord, 0, len(rows))
	for _, row := range rows {
		if row.Status != schedulerenum.TaskExecutionStatusPending && row.Status != schedulerenum.TaskExecutionStatusRetryPending && row.Status != schedulerenum.TaskExecutionStatusRunning {
			continue
		}
		canceled, err := r.MarkCanceled(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{ID: new(row.ID)}, finishedAt, operatorID)
		if err != nil {
			return nil, err
		}
		if canceled != nil {
			result = append(result, canceled)
		}
	}
	return result, nil
}

func (r *DelayedTaskExecutionRecordRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *DelayedTaskExecutionRecordRepo) getQuery(query *gen.DelayedTaskExecutionRecordQuery, req *contractrepository.DelayedTaskExecutionRecordGetReq) *gen.DelayedTaskExecutionRecordQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(delayedtaskexecutionrecord.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(delayedtaskexecutionrecord.IDIn(req.IDs...))
	}
	if req.DelayedTaskID != nil {
		query = query.Where(delayedtaskexecutionrecord.DelayedTaskIDEQ(*req.DelayedTaskID))
	}
	if req.IdempotencyKey != nil {
		query = query.Where(delayedtaskexecutionrecord.IdempotencyKey(*req.IdempotencyKey))
	}
	if req.BusinessKey != nil {
		query = query.Where(delayedtaskexecutionrecord.BusinessKey(*req.BusinessKey))
	}
	if req.Status != nil {
		query = query.Where(delayedtaskexecutionrecord.StatusEQ(delayedtaskexecutionrecord.Status(*req.Status)))
	}
	if req.TriggerType != nil {
		query = query.Where(delayedtaskexecutionrecord.TriggerTypeEQ(delayedtaskexecutionrecord.TriggerType(*req.TriggerType)))
	}
	if req.ScheduledAtFrom != nil {
		query = query.Where(delayedtaskexecutionrecord.ScheduledAtGTE(*req.ScheduledAtFrom))
	}
	if req.ScheduledAtTo != nil {
		query = query.Where(delayedtaskexecutionrecord.ScheduledAtLTE(*req.ScheduledAtTo))
	}
	if req.StartedAtFrom != nil {
		query = query.Where(delayedtaskexecutionrecord.StartedAtGTE(*req.StartedAtFrom))
	}
	if req.StartedAtTo != nil {
		query = query.Where(delayedtaskexecutionrecord.StartedAtLTE(*req.StartedAtTo))
	}
	if req.FinishedAtFrom != nil {
		query = query.Where(delayedtaskexecutionrecord.FinishedAtGTE(*req.FinishedAtFrom))
	}
	if req.FinishedAtTo != nil {
		query = query.Where(delayedtaskexecutionrecord.FinishedAtLTE(*req.FinishedAtTo))
	}
	if req.DurationMsFrom != nil {
		query = query.Where(delayedtaskexecutionrecord.DurationMsGTE(*req.DurationMsFrom))
	}
	if req.DurationMsTo != nil {
		query = query.Where(delayedtaskexecutionrecord.DurationMsLTE(*req.DurationMsTo))
	}
	return query
}

func (r *DelayedTaskExecutionRecordRepo) model(row *gen.DelayedTaskExecutionRecord) *model.DelayedTaskExecutionRecord {
	var duration *time.Duration
	if row.DurationMs != nil {
		duration = new(time.Duration(*row.DurationMs) * time.Millisecond)
	}
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.DelayedTaskExecutionRecord{
		ID:                 row.ID,
		DelayedTaskID:      row.DelayedTaskID,
		DelayedTaskVersion: row.DelayedTaskVersion,
		IdempotencyKey:     row.IdempotencyKey,
		BusinessKey:        row.BusinessKey,
		TriggerType:        schedulerenum.TaskTriggerType(row.TriggerType),
		ScheduleKey:        row.ScheduleKey,
		ScheduledAt:        row.ScheduledAt,
		StartedAt:          row.StartedAt,
		FinishedAt:         row.FinishedAt,
		Duration:           duration,
		Status:             schedulerenum.TaskExecutionStatus(row.Status),
		Attempt:            row.Attempt,
		MaxAttempts:        row.MaxAttempts,
		Timeout:            time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:         staleAfter,
		MisfirePolicy:      schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		WorkerID:           row.WorkerID,
		Payload:            row.Payload,
		LastError:          row.LastError,
		TraceID:            row.TraceID,
		OperatorID:         row.OperatorID,
		CanceledByID:       row.CanceledByID,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}
