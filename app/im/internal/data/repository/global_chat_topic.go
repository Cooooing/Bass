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
	"im/internal/data/gen/globalchattopic"
	"im/internal/enum"
)

var _ contractrepository.GlobalChatTopicRepo = (*GlobalChatTopicRepo)(nil)

// GlobalChatTopicRepo 是全局聊天室话题的 Ent 仓储。
type GlobalChatTopicRepo struct {
	db  *gen.Client
	sql *commonclient.SQLClient
}

func NewGlobalChatTopicRepo(db *gen.Client, sqlClient *commonclient.SQLClient) contractrepository.GlobalChatTopicRepo {
	return &GlobalChatTopicRepo{db: db, sql: sqlClient}
}

func (r *GlobalChatTopicRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *GlobalChatTopicRepo) Get(ctx context.Context, req *contractrepository.GlobalChatTopicReq) (*model.GlobalChatTopic, error) {
	query := r.query(r.client(ctx).GlobalChatTopic.Query(), req)
	if req != nil && req.LatestPublishedOnly {
		query = query.Order(gen.Desc(globalchattopic.FieldID))
	}
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}

func (r *GlobalChatTopicRepo) List(ctx context.Context, req *contractrepository.GlobalChatTopicReq) ([]*model.GlobalChatTopic, error) {
	rows, err := r.query(r.client(ctx).GlobalChatTopic.Query(), req).Order(gen.Desc(globalchattopic.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatTopic, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}

func (r *GlobalChatTopicRepo) Map(ctx context.Context, req *contractrepository.GlobalChatTopicReq) (map[int64]*model.GlobalChatTopic, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.GlobalChatTopic, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *GlobalChatTopicRepo) Page(ctx context.Context, req *contractrepository.GlobalChatTopicReq, pageReq *commonmodel.PageReq) (*contractrepository.GlobalChatTopicPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.client(ctx).GlobalChatTopic.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(globalchattopic.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatTopic, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return &contractrepository.GlobalChatTopicPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *GlobalChatTopicRepo) Count(ctx context.Context, req *contractrepository.GlobalChatTopicReq) (int, error) {
	return r.query(r.client(ctx).GlobalChatTopic.Query(), req).Count(ctx)
}

func (r *GlobalChatTopicRepo) Exist(ctx context.Context, req *contractrepository.GlobalChatTopicReq) (bool, error) {
	return r.query(r.client(ctx).GlobalChatTopic.Query(), req).Exist(ctx)
}

func (r *GlobalChatTopicRepo) query(query *gen.GlobalChatTopicQuery, req *contractrepository.GlobalChatTopicReq) *gen.GlobalChatTopicQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(globalchattopic.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(globalchattopic.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(globalchattopic.UserIDEQ(*req.UserID))
	}
	if req.PublishedOnly || req.LatestPublishedOnly {
		query = query.Where(globalchattopic.StatusEQ(globalchattopic.Status(enum.GlobalChatTopicStatusPublished)))
	}
	return query
}

func (*GlobalChatTopicRepo) model(row *gen.GlobalChatTopic) *model.GlobalChatTopic {
	return &model.GlobalChatTopic{ID: row.ID, UserID: row.UserID, Content: row.Content, PointsCost: row.PointsCost, Status: enum.GlobalChatTopicStatus(row.Status), CreatedAt: row.CreatedAt}
}

func (r *GlobalChatTopicRepo) NextID(ctx context.Context) (int64, error) {
	var id int64
	err := r.sql.DB.QueryRowContext(ctx, "SELECT nextval(pg_get_serial_sequence($1, 'id'))", constant.TablePrefixIM.String()+"global_chat_topics").Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("allocate global chat topic ID: %w", err)
	}
	return id, nil
}

func (r *GlobalChatTopicRepo) CreatePending(ctx context.Context, item *model.GlobalChatTopic) (*model.GlobalChatTopic, error) {
	row, err := r.client(ctx).GlobalChatTopic.Create().
		SetID(item.ID).
		SetUserID(item.UserID).
		SetContent(item.Content).
		SetPointsCost(item.PointsCost).
		SetStatus(globalchattopic.Status(enum.GlobalChatTopicStatusPending)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.GlobalChatTopic{
		ID:         row.ID,
		UserID:     row.UserID,
		Content:    row.Content,
		PointsCost: row.PointsCost,
		Status:     enum.GlobalChatTopicStatus(row.Status),
		CreatedAt:  row.CreatedAt,
	}, nil
}

func (r *GlobalChatTopicRepo) Publish(ctx context.Context, id int64) (*model.GlobalChatTopic, error) {
	client := r.client(ctx)
	row, err := r.query(client.GlobalChatTopic.Query(), &contractrepository.GlobalChatTopicReq{ID: &id}).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if row.Status != globalchattopic.Status(enum.GlobalChatTopicStatusPending) {
		return &model.GlobalChatTopic{
			ID:         row.ID,
			UserID:     row.UserID,
			Content:    row.Content,
			PointsCost: row.PointsCost,
			Status:     enum.GlobalChatTopicStatus(row.Status),
			CreatedAt:  row.CreatedAt,
		}, nil
	}
	updated, err := client.GlobalChatTopic.Update().
		Where(
			globalchattopic.IDEQ(row.ID),
			globalchattopic.StatusEQ(globalchattopic.Status(enum.GlobalChatTopicStatusPending)),
		).
		SetStatus(globalchattopic.Status(enum.GlobalChatTopicStatusPublished)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if updated == 0 {
		return r.Get(ctx, &contractrepository.GlobalChatTopicReq{ID: &id})
	}
	row.Status = globalchattopic.Status(enum.GlobalChatTopicStatusPublished)
	return &model.GlobalChatTopic{
		ID:         row.ID,
		UserID:     row.UserID,
		Content:    row.Content,
		PointsCost: row.PointsCost,
		Status:     enum.GlobalChatTopicStatus(row.Status),
		CreatedAt:  row.CreatedAt,
	}, nil
}

func (r *GlobalChatTopicRepo) Cancel(ctx context.Context, id int64) error {
	_, err := r.client(ctx).GlobalChatTopic.Update().
		Where(globalchattopic.IDEQ(id), globalchattopic.StatusEQ(globalchattopic.Status(enum.GlobalChatTopicStatusPending))).
		SetStatus(globalchattopic.Status(enum.GlobalChatTopicStatusCanceled)).
		Save(ctx)
	return err
}
