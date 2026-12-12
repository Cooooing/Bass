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
	schedulerenum "scheduler/internal/enum"

	"entgo.io/ent/dialect/sql"
)

type ScheduledTaskRepo struct {
	db *gen.Client
}

func NewScheduledTaskRepo(
	db *gen.Client,
) contractrepository.ScheduledTaskRepo {
	return &ScheduledTaskRepo{db: db}
}

func (r *ScheduledTaskRepo) Get(ctx context.Context, req *contractrepository.ScheduledTaskGetReq) (*model.ScheduledTask, error) {
	query := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.DeletedAtIsNil())
	row, err := r.getQuery(query, req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *ScheduledTaskRepo) List(ctx context.Context, req *contractrepository.ScheduledTaskGetReq) ([]*model.ScheduledTask, error) {
	query := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.DeletedAtIsNil())
	rows, err := r.getQuery(query, req).Order(scheduledtask.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTask, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *ScheduledTaskRepo) Map(ctx context.Context, req *contractrepository.ScheduledTaskGetReq) (map[int64]*model.ScheduledTask, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ScheduledTask, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ScheduledTaskRepo) Page(ctx context.Context, req *contractrepository.ScheduledTaskGetReq, pageReq *commonmodel.PageReq) (*contractrepository.ScheduledTaskPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.DeletedAtIsNil())
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(scheduledtask.ByID()).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.ScheduledTask, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.ScheduledTaskPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *ScheduledTaskRepo) Count(ctx context.Context, req *contractrepository.ScheduledTaskGetReq) (int, error) {
	query := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.DeletedAtIsNil())
	return r.getQuery(query, req).Count(ctx)
}

func (r *ScheduledTaskRepo) Exist(ctx context.Context, req *contractrepository.ScheduledTaskGetReq) (bool, error) {
	query := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.DeletedAtIsNil())
	return r.getQuery(query, req).Exist(ctx)
}

func (r *ScheduledTaskRepo) Upsert(ctx context.Context, row *model.ScheduledTask) (*model.ScheduledTask, error) {
	staleAfterSeconds := row.StaleAfterSeconds()
	if row.ID > 0 {
		current, err := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.ID(row.ID), scheduledtask.DeletedAtIsNil()).Only(ctx)
		if gen.IsNotFound(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		if err != nil {
			return nil, err
		}
		updated, err := r.getClient(ctx).ScheduledTask.UpdateOneID(row.ID).
			SetHandlerName(row.HandlerName.String()).
			SetTitle(row.Title).
			SetDescription(row.Description).
			SetEnabled(row.Enabled).
			SetCronSpec(row.CronSpec).
			SetPayload(row.Payload).
			SetTimeoutSeconds(row.TimeoutSeconds()).
			SetNillableStaleAfterSeconds(staleAfterSeconds).
			SetMaxAttempts(row.MaxAttempts).
			SetMisfirePolicy(scheduledtask.MisfirePolicy(row.MisfirePolicy)).
			SetAllowOverlap(row.AllowOverlap).
			SetUpdatedByID(row.UpdatedByID).
			SetVersion(max(current.Version, int64(1)) + 1).
			Save(ctx)
		if err != nil {
			return nil, err
		}
		return r.model(updated), nil
	}
	created, err := r.getClient(ctx).ScheduledTask.Create().
		SetHandlerName(row.HandlerName.String()).
		SetTitle(row.Title).
		SetDescription(row.Description).
		SetEnabled(row.Enabled).
		SetCronSpec(row.CronSpec).
		SetPayload(row.Payload).
		SetTimeoutSeconds(row.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMaxAttempts(row.MaxAttempts).
		SetMisfirePolicy(scheduledtask.MisfirePolicy(row.MisfirePolicy)).
		SetAllowOverlap(row.AllowOverlap).
		SetUpdatedByID(row.UpdatedByID).
		SetVersion(max(row.Version, int64(1))).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(created), nil
}

func (r *ScheduledTaskRepo) Lock(ctx context.Context, id int64) error {
	_, err := r.getClient(ctx).ScheduledTask.Query().Where(scheduledtask.ID(id), scheduledtask.DeletedAtIsNil(), func(s *sql.Selector) { s.ForUpdate() }).Only(ctx)
	return err
}

func (r *ScheduledTaskRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *ScheduledTaskRepo) getQuery(query *gen.ScheduledTaskQuery, req *contractrepository.ScheduledTaskGetReq) *gen.ScheduledTaskQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(scheduledtask.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(scheduledtask.IDIn(req.IDs...))
	}
	if req.HandlerName != nil {
		query = query.Where(scheduledtask.HandlerNameEQ(req.HandlerName.String()))
	}
	if len(req.HandlerNames) > 0 {
		values := make([]string, 0, len(req.HandlerNames))
		for _, handlerName := range req.HandlerNames {
			values = append(values, handlerName.String())
		}
		query = query.Where(scheduledtask.HandlerNameIn(values...))
	}
	if req.Title != nil {
		query = query.Where(scheduledtask.TitleContains(*req.Title))
	}
	if req.Enabled != nil {
		query = query.Where(scheduledtask.Enabled(*req.Enabled))
	}
	return query
}

func (r *ScheduledTaskRepo) model(row *gen.ScheduledTask) *model.ScheduledTask {
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.ScheduledTask{
		ID:            row.ID,
		HandlerName:   schedulerenum.TaskHandlerName(row.HandlerName),
		Title:         row.Title,
		Description:   row.Description,
		Enabled:       row.Enabled,
		CronSpec:      row.CronSpec,
		Payload:       row.Payload,
		Timeout:       time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:    staleAfter,
		MaxAttempts:   row.MaxAttempts,
		MisfirePolicy: schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		AllowOverlap:  row.AllowOverlap,
		Version:       max(row.Version, int64(1)),
		UpdatedByID:   row.UpdatedByID,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}
