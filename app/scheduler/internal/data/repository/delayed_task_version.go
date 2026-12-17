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
	"scheduler/internal/data/gen/delayedtaskversion"
	schedulerenum "scheduler/internal/enum"

	entsql "entgo.io/ent/dialect/sql"
)

type DelayedTaskVersionRepo struct {
	db *gen.Client
}

func NewDelayedTaskVersionRepo(
	db *gen.Client,
) contractrepository.DelayedTaskVersionRepo {
	return &DelayedTaskVersionRepo{db: db}
}

func (r *DelayedTaskVersionRepo) Get(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq) (*model.DelayedTaskVersion, error) {
	row, err := r.getQuery(r.getClient(ctx).DelayedTaskVersion.Query(), req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *DelayedTaskVersionRepo) List(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq) ([]*model.DelayedTaskVersion, error) {
	rows, err := r.getQuery(r.getClient(ctx).DelayedTaskVersion.Query(), req).Order(delayedtaskversion.ByDelayedTaskID(), delayedtaskversion.ByVersion(entsql.OrderDesc())).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTaskVersion, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *DelayedTaskVersionRepo) Map(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq) (map[int64]*model.DelayedTaskVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.DelayedTaskVersion, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *DelayedTaskVersionRepo) Page(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq, pageReq *commonmodel.PageReq) (*contractrepository.DelayedTaskVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).DelayedTaskVersion.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(delayedtaskversion.ByDelayedTaskID(), delayedtaskversion.ByVersion(entsql.OrderDesc())).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.DelayedTaskVersion, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.DelayedTaskVersionPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *DelayedTaskVersionRepo) Count(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq) (int, error) {
	return r.getQuery(r.getClient(ctx).DelayedTaskVersion.Query(), req).Count(ctx)
}

func (r *DelayedTaskVersionRepo) Exist(ctx context.Context, req *contractrepository.DelayedTaskVersionGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).DelayedTaskVersion.Query(), req).Exist(ctx)
}

func (r *DelayedTaskVersionRepo) LatestVersion(ctx context.Context, taskID int64) (int64, error) {
	row, err := r.getClient(ctx).DelayedTaskVersion.Query().
		Where(delayedtaskversion.DelayedTaskIDEQ(taskID)).
		Order(delayedtaskversion.ByVersion(entsql.OrderDesc())).
		First(ctx)
	if gen.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return row.Version, nil
}

func (r *DelayedTaskVersionRepo) EnsureInitial(ctx context.Context, task *model.DelayedTask) (bool, error) {
	if task == nil || task.ID <= 0 {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	client := r.getClient(ctx)
	if _, err := client.DelayedTask.Query().Where(
		delayedtask.ID(task.ID), delayedtask.DeletedAtIsNil(),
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

func (r *DelayedTaskVersionRepo) Create(ctx context.Context, task *model.DelayedTask) (*model.DelayedTaskVersion, error) {
	version, err := r.LatestVersion(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	staleAfterSeconds := task.StaleAfterSeconds()
	created, err := r.getClient(ctx).DelayedTaskVersion.Create().
		SetDelayedTaskID(task.ID).
		SetVersion(version + 1).
		SetHandlerName(task.HandlerName.String()).
		SetTitle(task.Title).
		SetDescription(task.Description).
		SetEnabled(task.Enabled).
		SetTimeoutSeconds(task.TimeoutSeconds()).
		SetNillableStaleAfterSeconds(staleAfterSeconds).
		SetMaxAttempts(task.MaxAttempts).
		SetMisfirePolicy(delayedtaskversion.MisfirePolicy(task.MisfirePolicy)).
		SetUpdatedByID(task.UpdatedByID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(created), nil
}

func (r *DelayedTaskVersionRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *DelayedTaskVersionRepo) getQuery(query *gen.DelayedTaskVersionQuery, req *contractrepository.DelayedTaskVersionGetReq) *gen.DelayedTaskVersionQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(delayedtaskversion.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(delayedtaskversion.IDIn(req.IDs...))
	}
	if req.DelayedTaskID != nil {
		query = query.Where(delayedtaskversion.DelayedTaskIDEQ(*req.DelayedTaskID))
	}
	if len(req.DelayedTaskIDs) > 0 {
		query = query.Where(delayedtaskversion.DelayedTaskIDIn(req.DelayedTaskIDs...))
	}
	if req.Version != nil {
		query = query.Where(delayedtaskversion.VersionEQ(*req.Version))
	}
	if len(req.Versions) > 0 {
		query = query.Where(delayedtaskversion.VersionIn(req.Versions...))
	}
	return query
}

func (r *DelayedTaskVersionRepo) model(row *gen.DelayedTaskVersion) *model.DelayedTaskVersion {
	var staleAfter *time.Duration
	if row.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration(*row.StaleAfterSeconds) * time.Second)
	}
	return &model.DelayedTaskVersion{
		ID:            row.ID,
		DelayedTaskID: row.DelayedTaskID,
		Version:       row.Version,
		HandlerName:   schedulerenum.TaskHandlerName(row.HandlerName),
		Title:         row.Title,
		Description:   row.Description,
		Enabled:       row.Enabled,
		Timeout:       time.Duration(row.TimeoutSeconds) * time.Second,
		StaleAfter:    staleAfter,
		MaxAttempts:   row.MaxAttempts,
		MisfirePolicy: schedulerenum.TaskMisfirePolicy(row.MisfirePolicy),
		UpdatedByID:   row.UpdatedByID,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}
