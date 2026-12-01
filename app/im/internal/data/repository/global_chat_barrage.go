package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"fmt"

	contractrepository "im/internal/biz/contract/repository"

	commonclient "common/pkg/client"
	"common/pkg/constant"
	utilent "common/pkg/util/ent"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/globalchatbarrage"
	"im/internal/enum"
)

var _ contractrepository.GlobalChatBarrageRepo = (*GlobalChatBarrageRepo)(nil)

type GlobalChatBarrageRepo struct {
	db  *gen.Client
	sql *commonclient.SQLClient
}

func NewGlobalChatBarrageRepo(db *gen.Client, sqlClient *commonclient.SQLClient) contractrepository.GlobalChatBarrageRepo {
	return &GlobalChatBarrageRepo{db: db, sql: sqlClient}
}

func (r *GlobalChatBarrageRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *GlobalChatBarrageRepo) Get(ctx context.Context, req *contractrepository.GlobalChatBarrageReq) (*model.GlobalChatBarrage, error) {
	row, err := r.query(r.client(ctx).GlobalChatBarrage.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *GlobalChatBarrageRepo) NextID(ctx context.Context) (int64, error) {
	var id int64
	err := r.sql.DB.QueryRowContext(ctx, "SELECT nextval(pg_get_serial_sequence($1, 'id'))", constant.TablePrefixIM.String()+"global_chat_barrages").Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("allocate global chat barrage ID: %w", err)
	}
	return id, nil
}

func (r *GlobalChatBarrageRepo) CreatePending(ctx context.Context, item *model.GlobalChatBarrage) (*model.GlobalChatBarrage, error) {
	row, err := r.client(ctx).GlobalChatBarrage.Create().
		SetID(item.ID).
		SetUserID(item.UserID).
		SetContent(item.Content).
		SetPointsCost(item.PointsCost).
		SetStatus(globalchatbarrage.Status(enum.GlobalChatBarrageStatusPending)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *GlobalChatBarrageRepo) Publish(ctx context.Context, id int64) (*model.GlobalChatBarrage, error) {
	client := r.client(ctx)
	row, err := r.query(client.GlobalChatBarrage.Query(), &contractrepository.GlobalChatBarrageReq{ID: &id}).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if row.Status != globalchatbarrage.Status(enum.GlobalChatBarrageStatusPending) {
		return r.model(row), nil
	}
	updated, err := client.GlobalChatBarrage.Update().
		Where(
			globalchatbarrage.IDEQ(row.ID),
			globalchatbarrage.StatusEQ(globalchatbarrage.Status(enum.GlobalChatBarrageStatusPending)),
		).
		SetStatus(globalchatbarrage.Status(enum.GlobalChatBarrageStatusPublished)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if updated == 0 {
		return r.Get(ctx, &contractrepository.GlobalChatBarrageReq{ID: &id})
	}
	row.Status = globalchatbarrage.Status(enum.GlobalChatBarrageStatusPublished)
	return r.model(row), nil
}

func (r *GlobalChatBarrageRepo) Cancel(ctx context.Context, id int64) error {
	_, err := r.client(ctx).GlobalChatBarrage.Update().
		Where(
			globalchatbarrage.IDEQ(id),
			globalchatbarrage.StatusEQ(globalchatbarrage.Status(enum.GlobalChatBarrageStatusPending)),
		).
		SetStatus(globalchatbarrage.Status(enum.GlobalChatBarrageStatusCanceled)).
		Save(ctx)
	return err
}

func (r *GlobalChatBarrageRepo) List(ctx context.Context, req *contractrepository.GlobalChatBarrageReq) ([]*model.GlobalChatBarrage, error) {
	rows, err := r.query(r.client(ctx).GlobalChatBarrage.Query(), req).Order(gen.Desc(globalchatbarrage.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatBarrage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *GlobalChatBarrageRepo) Map(ctx context.Context, req *contractrepository.GlobalChatBarrageReq) (map[int64]*model.GlobalChatBarrage, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.GlobalChatBarrage, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *GlobalChatBarrageRepo) Page(ctx context.Context, req *contractrepository.GlobalChatBarrageReq, pageReq *commonmodel.PageReq) (*contractrepository.GlobalChatBarragePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.client(ctx).GlobalChatBarrage.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(globalchatbarrage.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatBarrage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.GlobalChatBarragePageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *GlobalChatBarrageRepo) Count(ctx context.Context, req *contractrepository.GlobalChatBarrageReq) (int, error) {
	return r.query(r.client(ctx).GlobalChatBarrage.Query(), req).Count(ctx)
}

func (r *GlobalChatBarrageRepo) Exist(ctx context.Context, req *contractrepository.GlobalChatBarrageReq) (bool, error) {
	return r.query(r.client(ctx).GlobalChatBarrage.Query(), req).Exist(ctx)
}

func (r *GlobalChatBarrageRepo) query(query *gen.GlobalChatBarrageQuery, req *contractrepository.GlobalChatBarrageReq) *gen.GlobalChatBarrageQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(globalchatbarrage.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(globalchatbarrage.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(globalchatbarrage.UserIDEQ(*req.UserID))
	}
	if req.AfterID != nil {
		query = query.Where(globalchatbarrage.IDLT(*req.AfterID))
	}
	if req.PublishedOnly {
		query = query.Where(globalchatbarrage.StatusEQ(globalchatbarrage.Status(enum.GlobalChatBarrageStatusPublished)))
	}
	return query
}

func (*GlobalChatBarrageRepo) model(row *gen.GlobalChatBarrage) *model.GlobalChatBarrage {
	if row == nil {
		return nil
	}
	return &model.GlobalChatBarrage{
		ID:         row.ID,
		UserID:     row.UserID,
		Content:    row.Content,
		PointsCost: row.PointsCost,
		Status:     enum.GlobalChatBarrageStatus(row.Status),
		CreatedAt:  row.CreatedAt,
	}
}
