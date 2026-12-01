package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/biz/model"
	"content/internal/data/gen"
	"content/internal/data/gen/moonbreeze"

	utilent "common/pkg/util/ent"
)

var _ contractrepository.MoonbreezeRepo = (*MoonbreezeRepo)(nil)

type MoonbreezeRepo struct {
	db *gen.Client
}

func NewMoonbreezeRepo(db *gen.Client) contractrepository.MoonbreezeRepo {
	return &MoonbreezeRepo{db: db}
}

func (r *MoonbreezeRepo) client(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *MoonbreezeRepo) Create(ctx context.Context, row *model.Moonbreeze) (*model.Moonbreeze, error) {
	saved, err := r.client(ctx).Moonbreeze.Create().
		SetContent(row.Content).
		SetAuthorID(row.AuthorID).
		SetNillableCity(row.City).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.moonbreezeModel(saved), nil
}

func (r *MoonbreezeRepo) Get(ctx context.Context, req *contractrepository.MoonbreezeReq) (*model.Moonbreeze, error) {
	rows, err := r.List(ctx, req)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *MoonbreezeRepo) List(ctx context.Context, req *contractrepository.MoonbreezeReq) ([]*model.Moonbreeze, error) {
	rows, err := r.query(ctx, req).Order(gen.Desc(moonbreeze.FieldCreatedAt), gen.Desc(moonbreeze.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.models(rows), nil
}

func (r *MoonbreezeRepo) Map(ctx context.Context, req *contractrepository.MoonbreezeReq) (map[int64]*model.Moonbreeze, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.Moonbreeze, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *MoonbreezeRepo) Count(ctx context.Context, req *contractrepository.MoonbreezeReq) (int, error) {
	return r.query(ctx, req).Count(ctx)
}

func (r *MoonbreezeRepo) Exist(ctx context.Context, req *contractrepository.MoonbreezeReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *MoonbreezeRepo) Page(ctx context.Context, req *contractrepository.MoonbreezeReq, pageReq *commonmodel.PageReq) (*contractrepository.MoonbreezePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	rows, err := r.query(ctx, req).
		Order(gen.Desc(moonbreeze.FieldCreatedAt), gen.Desc(moonbreeze.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.MoonbreezePageResp{Rows: r.models(rows)}, nil
}

// query 让清风明月的标准读取入口复用相同过滤条件。
func (r *MoonbreezeRepo) query(ctx context.Context, req *contractrepository.MoonbreezeReq) *gen.MoonbreezeQuery {
	if req == nil {
		req = &contractrepository.MoonbreezeReq{}
	}
	query := r.client(ctx).Moonbreeze.Query()
	if len(req.AuthorIDs) > 0 {
		query = query.Where(moonbreeze.AuthorIDIn(req.AuthorIDs...))
	}
	if len(req.ExcludedAuthorIDs) > 0 {
		query = query.Where(moonbreeze.AuthorIDNotIn(req.ExcludedAuthorIDs...))
	}
	if req.BeforeAt != nil && req.BeforeID != nil {
		query = query.Where(moonbreeze.Or(
			moonbreeze.CreatedAtLT(*req.BeforeAt),
			moonbreeze.And(moonbreeze.CreatedAtEQ(*req.BeforeAt), moonbreeze.IDLT(*req.BeforeID)),
		))
	}
	return query
}

// models 将持久化动态列表转换为领域模型。
func (r *MoonbreezeRepo) models(rows []*gen.Moonbreeze) []*model.Moonbreeze {
	result := make([]*model.Moonbreeze, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.moonbreezeModel(row))
	}
	return result
}

func (*MoonbreezeRepo) moonbreezeModel(row *gen.Moonbreeze) *model.Moonbreeze {
	if row == nil {
		return nil
	}
	return &model.Moonbreeze{
		ID:        row.ID,
		Content:   row.Content,
		AuthorID:  row.AuthorID,
		City:      row.City,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
