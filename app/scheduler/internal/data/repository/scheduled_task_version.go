package repository

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"time"

	contractrepository "scheduler/internal/biz/contract/repository"

	"scheduler/internal/biz/model"
	"scheduler/internal/data/gen"
	"scheduler/internal/data/gen/scheduledtask"
	"scheduler/internal/data/gen/scheduledtaskversion"
	schedulerenum "scheduler/internal/enum"

	entsql "entgo.io/ent/dialect/sql"
)

type ScheduledTaskVersionRepo struct {
	db *gen.Client
}

func NewScheduledTaskVersionRepo(
	db *gen.Client,
) contractrepository.ScheduledTaskVersionRepo {
	return &ScheduledTaskVersionRepo{db: db}
}

func (r *ScheduledTaskVersionRepo) Get(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq) (*model.ScheduledTaskVersion, error) {
	row, err := r.getQuery(r.getClient(ctx).ScheduledTaskVersion.Query(), req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *ScheduledTaskVersionRepo) List(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq) ([]*model.ScheduledTaskVersion, error) {
	rows, err := r.getQuery(r.getClient(ctx).ScheduledTaskVersion.Query(), req).
		Order(
			scheduledtaskversion.ByScheduledTaskID(),
			scheduledtaskversion.ByVersion(entsql.OrderDesc()),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTaskVersion, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *ScheduledTaskVersionRepo) Map(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq) (map[int64]*model.ScheduledTaskVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ScheduledTaskVersion, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ScheduledTaskVersionRepo) Page(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq, pageReq *commonmodel.PageReq) (*contractrepository.ScheduledTaskVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).ScheduledTaskVersion.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(scheduledtaskversion.ByScheduledTaskID(), scheduledtaskversion.ByVersion(entsql.OrderDesc())).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTaskVersion, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.ScheduledTaskVersionPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *ScheduledTaskVersionRepo) Count(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq) (int, error) {
	return r.getQuery(r.getClient(ctx).ScheduledTaskVersion.Query(), req).Count(ctx)
}

func (r *ScheduledTaskVersionRepo) Exist(ctx context.Context, req *contractrepository.ScheduledTaskVersionGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).ScheduledTaskVersion.Query(), req).Exist(ctx)
}

func (r *ScheduledTaskVersionRepo) LatestVersion(ctx context.Context, taskID int64) (int64, error) {
	row, err := r.getClient(ctx).ScheduledTaskVersion.Query().
		Where(scheduledtaskversion.ScheduledTaskIDEQ(taskID)).
		Order(scheduledtaskversion.ByVersion(entsql.OrderDesc())).
		First(ctx)
	if gen.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return row.Version, nil
}

func (r *ScheduledTaskVersionRepo) EnsureInitial(ctx context.Context, task *model.ScheduledTask) (bool, error) {
	if task == nil || task.ID <= 0 {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	client := r.getClient(ctx)
	if _, err := client.ScheduledTask.Query().Where(
		scheduledtask.ID(task.ID), scheduledtask.DeletedAtIsNil(),
		func(selector *entsql.Selector) { selector.ForUpdate() },
	).Only(ctx); err != nil {
		return false, err
	}
	version, err := r.LatestVersion(ctx, task.ID)
	if err != nil || version > 0 {
		return false, err
	}
	_, err = r.Create(ctx, task)
	return err == nil, err
}

func (r *ScheduledTaskVersionRepo) Create(ctx context.Context, task *model.ScheduledTask) (*model.ScheduledTaskVersion, error) {
	version, err := r.LatestVersion(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	staleAfterSeconds := task.StaleAfterSeconds()
	created, err := r.getClient(ctx).ScheduledTaskVersion.Create().
		SetScheduledTaskID(task.ID).
		SetVersion(version + 1).
		SetHandlerName(task.HandlerName.String()).
		SetTitle(task.Title).
		SetDescription(task.Description).
		SetEnabled(task.Enabled).
		SetCronSpec(task.CronSpec).
		SetPayload(task.Payload).
		SetTimeoutSeconds(task.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMaxAttempts(task.MaxAttempts).
		SetMisfirePolicy(scheduledtaskversion.MisfirePolicy(task.MisfirePolicy)).
		SetAllowOverlap(task.AllowOverlap).
		SetUpdatedByID(task.UpdatedByID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(created), nil
}

func (r *ScheduledTaskVersionRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *ScheduledTaskVersionRepo) getQuery(query *gen.ScheduledTaskVersionQuery, req *contractrepository.ScheduledTaskVersionGetReq) *gen.ScheduledTaskVersionQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(scheduledtaskversion.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(scheduledtaskversion.IDIn(req.IDs...))
	}
	if req.ScheduledTaskID != nil {
		query = query.Where(scheduledtaskversion.ScheduledTaskIDEQ(*req.ScheduledTaskID))
	}
	if len(req.ScheduledTaskIDs) > 0 {
		query = query.Where(scheduledtaskversion.ScheduledTaskIDIn(req.ScheduledTaskIDs...))
	}
	if req.Version != nil {
		query = query.Where(scheduledtaskversion.VersionEQ(*req.Version))
	}
	if len(req.Versions) > 0 {
		query = query.Where(scheduledtaskversion.VersionIn(req.Versions...))
	}
	return query
}

func (r *ScheduledTaskVersionRepo) model(row *gen.ScheduledTaskVersion) *model.ScheduledTaskVersion {
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.ScheduledTaskVersion{
		ID:              row.ID,
		ScheduledTaskID: row.ScheduledTaskID,
		Version:         row.Version,
		HandlerName:     schedulerenum.TaskHandlerName(row.HandlerName),
		Title:           row.Title,
		Description:     row.Description,
		Enabled:         row.Enabled,
		CronSpec:        row.CronSpec,
		Payload:         row.Payload,
		Timeout:         time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:      staleAfter,
		MaxAttempts:     row.MaxAttempts,
		MisfirePolicy:   schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		AllowOverlap:    row.AllowOverlap,
		UpdatedByID:     row.UpdatedByID,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
