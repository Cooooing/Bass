package repository

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"database/sql"
	"errors"
	"time"

	contractrepository "scheduler/internal/biz/contract/repository"

	"scheduler/internal/biz/model"
	"scheduler/internal/data/gen"
	"scheduler/internal/data/gen/scheduledtaskexecutionrecord"
	schedulerenum "scheduler/internal/enum"

	entsql "entgo.io/ent/dialect/sql"
)

type ScheduledTaskExecutionRecordRepo struct {
	db *gen.Client
}

func NewScheduledTaskExecutionRecordRepo(
	db *gen.Client,
) contractrepository.ScheduledTaskExecutionRecordRepo {
	return &ScheduledTaskExecutionRecordRepo{db: db}
}

func (r *ScheduledTaskExecutionRecordRepo) Get(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq) (*model.ScheduledTaskExecutionRecord, error) {
	row, err := r.getQuery(r.getClient(ctx).ScheduledTaskExecutionRecord.Query(), req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *ScheduledTaskExecutionRecordRepo) List(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq) ([]*model.ScheduledTaskExecutionRecord, error) {
	rows, err := r.getQuery(r.getClient(ctx).ScheduledTaskExecutionRecord.Query(), req).Order(scheduledtaskexecutionrecord.ByScheduledAt(entsql.OrderDesc())).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTaskExecutionRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *ScheduledTaskExecutionRecordRepo) Map(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq) (map[int64]*model.ScheduledTaskExecutionRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ScheduledTaskExecutionRecord, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ScheduledTaskExecutionRecordRepo) Page(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq, pageReq *commonmodel.PageReq) (*contractrepository.ScheduledTaskExecutionRecordPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).ScheduledTaskExecutionRecord.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(
		scheduledtaskexecutionrecord.ByScheduledAt(entsql.OrderDesc()),
		scheduledtaskexecutionrecord.ByID(entsql.OrderDesc()),
	).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTaskExecutionRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.ScheduledTaskExecutionRecordPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *ScheduledTaskExecutionRecordRepo) Count(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq) (int, error) {
	return r.getQuery(r.getClient(ctx).ScheduledTaskExecutionRecord.Query(), req).Count(ctx)
}

func (r *ScheduledTaskExecutionRecordRepo) Exist(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).ScheduledTaskExecutionRecord.Query(), req).Exist(ctx)
}

func (r *ScheduledTaskExecutionRecordRepo) HasRunning(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordHasRunningReq) (bool, error) {
	return r.getClient(ctx).ScheduledTaskExecutionRecord.Query().
		Where(
			scheduledtaskexecutionrecord.ScheduledTaskIDEQ(req.ScheduledTaskID),
			scheduledtaskexecutionrecord.StatusIn(
				scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending),
				scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRetryPending),
				scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning),
			),
		).
		Exist(ctx)
}

func (r *ScheduledTaskExecutionRecordRepo) Create(
	ctx context.Context,
	req *contractrepository.ScheduledTaskExecutionRecordCreateReq,
) (*contractrepository.ScheduledTaskExecutionRecordCreateResp, error) {
	record := req.Record
	var durationMs *int64
	if record.Duration != nil {
		durationMs = new(record.Duration.Milliseconds())
	}
	staleAfterSeconds := record.StaleAfterSeconds()
	id, err := r.getClient(ctx).ScheduledTaskExecutionRecord.Create().
		SetScheduledTaskID(record.ScheduledTaskID).
		SetScheduledTaskVersion(record.ScheduledTaskVersion).
		SetTriggerType(scheduledtaskexecutionrecord.TriggerType(record.TriggerType)).
		SetScheduleKey(record.ScheduleKey).
		SetScheduledAt(record.ScheduledAt).
		SetNillableStartedAt(record.StartedAt).
		SetNillableFinishedAt(record.FinishedAt).
		SetNillableDurationMs(durationMs).
		SetStatus(scheduledtaskexecutionrecord.Status(req.Status)).
		SetAttempt(record.Attempt).
		SetMaxAttempts(record.MaxAttempts).
		SetTimeoutSeconds(record.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMisfirePolicy(scheduledtaskexecutionrecord.MisfirePolicy(record.MisfirePolicy)).
		SetWorkerID(record.WorkerID).
		SetPayload(record.Payload).
		SetLastError(record.LastError).
		SetTraceID(record.TraceID).
		SetOperatorID(record.OperatorID).
		SetCanceledByID(record.CanceledByID).
		OnConflictColumns(
			scheduledtaskexecutionrecord.FieldScheduledTaskID,
			scheduledtaskexecutionrecord.FieldTriggerType,
			scheduledtaskexecutionrecord.FieldScheduleKey,
		).
		DoNothing().
		ID(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		triggerType := record.TriggerType
		existing, getErr := r.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{
			ScheduledTaskID: &record.ScheduledTaskID,
			ScheduleKey:     &record.ScheduleKey,
			TriggerType:     &triggerType,
		})
		return &contractrepository.ScheduledTaskExecutionRecordCreateResp{Conflict: true, Row: existing}, getErr
	}
	if err != nil {
		return nil, err
	}
	created, err := r.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ID: &id})
	if err != nil {
		return nil, err
	}
	return &contractrepository.ScheduledTaskExecutionRecordCreateResp{Row: created, Created: true}, nil
}

func (r *ScheduledTaskExecutionRecordRepo) BindLegacyVersion(ctx context.Context, taskID int64, version int64) error {
	_, err := r.getClient(ctx).ScheduledTaskExecutionRecord.Update().Where(
		scheduledtaskexecutionrecord.ScheduledTaskIDEQ(taskID),
		scheduledtaskexecutionrecord.ScheduledTaskVersionEQ(0),
		scheduledtaskexecutionrecord.StatusIn(
			scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending),
			scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRetryPending),
		),
	).SetScheduledTaskVersion(version).Save(ctx)
	return err
}

func (r *ScheduledTaskExecutionRecordRepo) Claim(ctx context.Context, req *contractrepository.ScheduledTaskExecutionRecordClaimReq) (*contractrepository.ScheduledTaskExecutionRecordClaimResp, error) {
	affected, err := r.getClient(ctx).ScheduledTaskExecutionRecord.Update().
		Where(
			scheduledtaskexecutionrecord.ID(req.ID),
			scheduledtaskexecutionrecord.StatusIn(
				scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending),
				scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRetryPending),
			),
		).
		SetStatus(scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning)).
		SetStartedAt(req.StartedAt).
		ClearFinishedAt().
		ClearDurationMs().
		SetWorkerID(req.WorkerID).
		SetLastError("").
		AddAttempt(1).
		Save(ctx)
	if err != nil || affected == 0 {
		return &contractrepository.ScheduledTaskExecutionRecordClaimResp{}, err
	}
	row, err := r.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ID: &req.ID})
	if err != nil {
		return nil, err
	}
	return &contractrepository.ScheduledTaskExecutionRecordClaimResp{Row: row, Claimed: true}, nil
}

func (r *ScheduledTaskExecutionRecordRepo) MarkFinished(
	ctx context.Context,
	req *contractrepository.ScheduledTaskExecutionRecordMarkFinishedReq,
) (*contractrepository.ScheduledTaskExecutionRecordMarkFinishedResp, error) {
	row, err := r.getClient(ctx).ScheduledTaskExecutionRecord.UpdateOneID(req.ID).
		Where(
			scheduledtaskexecutionrecord.StatusEQ(scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusRunning)),
			scheduledtaskexecutionrecord.WorkerIDEQ(req.WorkerID),
			scheduledtaskexecutionrecord.AttemptEQ(req.Attempt),
		).
		SetStatus(scheduledtaskexecutionrecord.Status(req.Status)).
		SetFinishedAt(req.FinishedAt).
		SetDurationMs(req.Duration.Milliseconds()).
		SetLastError(req.LastError).
		Save(ctx)
	if gen.IsNotFound(err) {
		current, getErr := r.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ID: &req.ID})
		if getErr != nil {
			return nil, getErr
		}
		return &contractrepository.ScheduledTaskExecutionRecordMarkFinishedResp{Row: current}, nil
	}
	if err != nil {
		return nil, err
	}
	return &contractrepository.ScheduledTaskExecutionRecordMarkFinishedResp{Row: r.model(row), Updated: true}, nil
}

func (r *ScheduledTaskExecutionRecordRepo) MarkDispatchFailed(ctx context.Context, id int64, finishedAt time.Time, reason string) error {
	_, err := r.getClient(ctx).ScheduledTaskExecutionRecord.Update().
		Where(
			scheduledtaskexecutionrecord.ID(id),
			scheduledtaskexecutionrecord.StatusEQ(scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusPending)),
		).
		SetStatus(scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusFailed)).
		SetFinishedAt(finishedAt).
		SetDurationMs(0).
		SetLastError(reason).
		Save(ctx)
	return err
}

func (r *ScheduledTaskExecutionRecordRepo) MarkCanceled(ctx context.Context, id int64, finishedAt time.Time, operatorID int64) (*model.ScheduledTaskExecutionRecord, error) {
	row, err := r.getClient(ctx).ScheduledTaskExecutionRecord.UpdateOneID(id).
		Where(scheduledtaskexecutionrecord.StatusEQ(scheduledtaskexecutionrecord.StatusRunning)).
		SetStatus(scheduledtaskexecutionrecord.Status(schedulerenum.TaskExecutionStatusCanceled)).
		SetFinishedAt(finishedAt).
		SetCanceledByID(operatorID).
		SetLastError("scheduler execution canceled").
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *ScheduledTaskExecutionRecordRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *ScheduledTaskExecutionRecordRepo) getQuery(
	query *gen.ScheduledTaskExecutionRecordQuery,
	req *contractrepository.ScheduledTaskExecutionRecordGetReq,
) *gen.ScheduledTaskExecutionRecordQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(scheduledtaskexecutionrecord.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(scheduledtaskexecutionrecord.IDIn(req.IDs...))
	}
	if req.ScheduledTaskID != nil {
		query = query.Where(scheduledtaskexecutionrecord.ScheduledTaskIDEQ(*req.ScheduledTaskID))
	}
	if req.ScheduledAt != nil {
		query = query.Where(scheduledtaskexecutionrecord.ScheduledAtEQ(*req.ScheduledAt))
	}
	if req.ScheduleKey != nil {
		query = query.Where(scheduledtaskexecutionrecord.ScheduleKey(*req.ScheduleKey))
	}
	if req.Status != nil {
		query = query.Where(scheduledtaskexecutionrecord.StatusEQ(scheduledtaskexecutionrecord.Status(*req.Status)))
	}
	if req.TriggerType != nil {
		query = query.Where(scheduledtaskexecutionrecord.TriggerTypeEQ(scheduledtaskexecutionrecord.TriggerType(*req.TriggerType)))
	}
	if req.ScheduledAtFrom != nil {
		query = query.Where(scheduledtaskexecutionrecord.ScheduledAtGTE(*req.ScheduledAtFrom))
	}
	if req.ScheduledAtTo != nil {
		query = query.Where(scheduledtaskexecutionrecord.ScheduledAtLTE(*req.ScheduledAtTo))
	}
	if req.StartedAtFrom != nil {
		query = query.Where(scheduledtaskexecutionrecord.StartedAtGTE(*req.StartedAtFrom))
	}
	if req.StartedAtTo != nil {
		query = query.Where(scheduledtaskexecutionrecord.StartedAtLTE(*req.StartedAtTo))
	}
	if req.FinishedAtFrom != nil {
		query = query.Where(scheduledtaskexecutionrecord.FinishedAtGTE(*req.FinishedAtFrom))
	}
	if req.FinishedAtTo != nil {
		query = query.Where(scheduledtaskexecutionrecord.FinishedAtLTE(*req.FinishedAtTo))
	}
	if req.DurationMsFrom != nil {
		query = query.Where(scheduledtaskexecutionrecord.DurationMsGTE(*req.DurationMsFrom))
	}
	if req.DurationMsTo != nil {
		query = query.Where(scheduledtaskexecutionrecord.DurationMsLTE(*req.DurationMsTo))
	}
	return query
}

func (r *ScheduledTaskExecutionRecordRepo) model(row *gen.ScheduledTaskExecutionRecord) *model.ScheduledTaskExecutionRecord {
	var duration *time.Duration
	if row.DurationMs != nil {
		duration = new(time.Duration(*row.DurationMs) * time.Millisecond)
	}
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.ScheduledTaskExecutionRecord{
		ID:                   row.ID,
		ScheduledTaskID:      row.ScheduledTaskID,
		ScheduledTaskVersion: row.ScheduledTaskVersion,
		TriggerType:          schedulerenum.TaskTriggerType(row.TriggerType),
		ScheduleKey:          row.ScheduleKey,
		ScheduledAt:          row.ScheduledAt,
		StartedAt:            row.StartedAt,
		FinishedAt:           row.FinishedAt,
		Duration:             duration,
		Status:               schedulerenum.TaskExecutionStatus(row.Status),
		Attempt:              row.Attempt,
		MaxAttempts:          row.MaxAttempts,
		Timeout:              time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:           staleAfter,
		MisfirePolicy:        schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		WorkerID:             row.WorkerID,
		Payload:              row.Payload,
		LastError:            row.LastError,
		TraceID:              row.TraceID,
		OperatorID:           row.OperatorID,
		CanceledByID:         row.CanceledByID,
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}
}
