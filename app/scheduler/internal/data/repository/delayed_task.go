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
	"scheduler/internal/data/gen/delayedtask"
	schedulerenum "scheduler/internal/enum"

	"entgo.io/ent/dialect/sql"
)

type DelayedTaskRepo struct {
	db *gen.Client
}

func NewDelayedTaskRepo(
	db *gen.Client,
) contractrepository.DelayedTaskRepo {
	return &DelayedTaskRepo{db: db}
}

func (r *DelayedTaskRepo) Get(ctx context.Context, req *contractrepository.DelayedTaskGetReq) (*model.DelayedTask, error) {
	query := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.DeletedAtIsNil())
	row, err := r.getQuery(query, req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *DelayedTaskRepo) List(ctx context.Context, req *contractrepository.DelayedTaskGetReq) ([]*model.DelayedTask, error) {
	query := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.DeletedAtIsNil())
	rows, err := r.getQuery(query, req).Order(delayedtask.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTask, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *DelayedTaskRepo) Map(ctx context.Context, req *contractrepository.DelayedTaskGetReq) (map[int64]*model.DelayedTask, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.DelayedTask, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *DelayedTaskRepo) Page(ctx context.Context, req *contractrepository.DelayedTaskGetReq, pageReq *commonmodel.PageReq) (*contractrepository.DelayedTaskPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.DeletedAtIsNil())
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(delayedtask.ByID()).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTask, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.DelayedTaskPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *DelayedTaskRepo) Count(ctx context.Context, req *contractrepository.DelayedTaskGetReq) (int, error) {
	query := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.DeletedAtIsNil())
	return r.getQuery(query, req).Count(ctx)
}

func (r *DelayedTaskRepo) Exist(ctx context.Context, req *contractrepository.DelayedTaskGetReq) (bool, error) {
	query := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.DeletedAtIsNil())
	return r.getQuery(query, req).Exist(ctx)
}

func (r *DelayedTaskRepo) Upsert(ctx context.Context, row *model.DelayedTask) (*model.DelayedTask, error) {
	staleAfterSeconds := row.StaleAfterSeconds()
	if row.ID > 0 {
		current, err := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.ID(row.ID), delayedtask.DeletedAtIsNil()).Only(ctx)
		if gen.IsNotFound(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		if err != nil {
			return nil, err
		}
		updated, err := r.getClient(ctx).DelayedTask.UpdateOneID(row.ID).
			SetHandlerName(row.HandlerName.String()).
			SetTitle(row.Title).
			SetDescription(row.Description).
			SetEnabled(row.Enabled).
			SetTimeoutSeconds(row.TimeoutSeconds()).
			SetNillableStaleAfterSeconds(staleAfterSeconds).
			SetMaxAttempts(row.MaxAttempts).
			SetMisfirePolicy(delayedtask.MisfirePolicy(row.MisfirePolicy)).
			SetUpdatedByID(row.UpdatedByID).
			SetVersion(max(current.Version, int64(1)) + 1).
			Save(ctx)
		if err != nil {
			return nil, err
		}
		return r.model(updated), nil
	}
	created, err := r.getClient(ctx).DelayedTask.Create().
		SetHandlerName(row.HandlerName.String()).
		SetTitle(row.Title).
		SetDescription(row.Description).
		SetEnabled(row.Enabled).
		SetTimeoutSeconds(row.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMaxAttempts(row.MaxAttempts).
		SetMisfirePolicy(delayedtask.MisfirePolicy(row.MisfirePolicy)).
		SetUpdatedByID(row.UpdatedByID).
		SetVersion(max(row.Version, int64(1))).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(created), nil
}

func (r *DelayedTaskRepo) Lock(ctx context.Context, id int64) error {
	_, err := r.getClient(ctx).DelayedTask.Query().Where(delayedtask.ID(id), delayedtask.DeletedAtIsNil(), func(s *sql.Selector) { s.ForUpdate() }).Only(ctx)
	return err
}

func (r *DelayedTaskRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *DelayedTaskRepo) getQuery(query *gen.DelayedTaskQuery, req *contractrepository.DelayedTaskGetReq) *gen.DelayedTaskQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(delayedtask.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(delayedtask.IDIn(req.IDs...))
	}
	if req.HandlerName != nil {
		query = query.Where(delayedtask.HandlerNameEQ(req.HandlerName.String()))
	}
	if len(req.HandlerNames) > 0 {
		values := make([]string, 0, len(req.HandlerNames))
		for _, handlerName := range req.HandlerNames {
			values = append(values, handlerName.String())
		}
		query = query.Where(delayedtask.HandlerNameIn(values...))
	}
	if req.Title != nil {
		query = query.Where(delayedtask.TitleContains(*req.Title))
	}
	if req.Enabled != nil {
		query = query.Where(delayedtask.Enabled(*req.Enabled))
	}
	return query
}

func (r *DelayedTaskRepo) model(row *gen.DelayedTask) *model.DelayedTask {
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.DelayedTask{
		ID:            row.ID,
		HandlerName:   schedulerenum.TaskHandlerName(row.HandlerName),
		Title:         row.Title,
		Description:   row.Description,
		Enabled:       row.Enabled,
		Timeout:       time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:    staleAfter,
		MaxAttempts:   row.MaxAttempts,
		MisfirePolicy: schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		Version:       max(row.Version, int64(1)),
		UpdatedByID:   row.UpdatedByID,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}
