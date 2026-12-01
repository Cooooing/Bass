package repository

import (
	commonmodel "common/pkg/model"
	"common/pkg/util/ent"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/biz/model"
	"content/internal/data/gen"
	"content/internal/data/gen/article"
	"content/internal/data/gen/articleviewrecord"

	"entgo.io/ent/dialect/sql"
)

var _ contractrepository.ArticleViewRecordRepo = (*ArticleViewRecordRepo)(nil)

type ArticleViewRecordRepo struct {
	db *gen.Client
}

func NewArticleViewRecordRepo(
	db *gen.Client,
) contractrepository.ArticleViewRecordRepo {
	return &ArticleViewRecordRepo{
		db: db,
	}
}

func (r *ArticleViewRecordRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := ent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *ArticleViewRecordRepo) Save(ctx context.Context, record *model.ArticleViewRecord) error {
	create := r.getClient(ctx).ArticleViewRecord.Create().
		SetArticleID(record.ArticleID).
		SetUserID(record.UserID).
		SetNillableIP(record.IP).
		SetNillableUserAgent(record.UserAgent).
		SetNillableBrowserFingerprint(record.BrowserFingerprint)
	if record.ViewedAt != nil {
		create.SetViewedAt(*record.ViewedAt)
	}
	return create.OnConflict(
		sql.ConflictColumns(articleviewrecord.FieldArticleID, articleviewrecord.FieldUserID),
	).UpdateNewValues().Exec(ctx)
}

func (r *ArticleViewRecordRepo) Get(ctx context.Context, req *contractrepository.ArticleViewRecordReq) (*model.ArticleViewRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *ArticleViewRecordRepo) List(ctx context.Context, req *contractrepository.ArticleViewRecordReq) ([]*model.ArticleViewRecord, error) {
	records, err := r.query(ctx, req).Order(gen.Desc(articleviewrecord.FieldViewedAt), gen.Desc(articleviewrecord.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.ArticleViewRecord, 0, len(records))
	for _, record := range records {
		rows = append(rows, r.model(record))
	}
	return rows, nil
}

func (r *ArticleViewRecordRepo) Map(ctx context.Context, req *contractrepository.ArticleViewRecordReq) (map[int64]*model.ArticleViewRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ArticleViewRecord, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ArticleViewRecordRepo) Count(ctx context.Context, req *contractrepository.ArticleViewRecordReq) (int, error) {
	return r.query(ctx, req).Count(ctx)
}

func (r *ArticleViewRecordRepo) Exist(ctx context.Context, req *contractrepository.ArticleViewRecordReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *ArticleViewRecordRepo) Page(
	ctx context.Context,
	req *contractrepository.ArticleViewRecordReq,
	pageReq *commonmodel.PageReq,
) (*contractrepository.ArticleViewRecordPageResp, error) {
	if req == nil {
		req = &contractrepository.ArticleViewRecordReq{}
	}
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(ctx, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	records, err := query.
		Order(gen.Desc(articleviewrecord.FieldViewedAt), gen.Desc(articleviewrecord.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.ArticleViewRecord, 0, len(records))
	for _, record := range records {
		rows = append(rows, r.model(record))
	}
	return &contractrepository.ArticleViewRecordPageResp{
		Rows: rows,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

// query 构建浏览记录的公开文章查询，确保列表、映射和分页遵循同一可见性条件。
func (r *ArticleViewRecordRepo) query(ctx context.Context, req *contractrepository.ArticleViewRecordReq) *gen.ArticleViewRecordQuery {
	if req == nil {
		req = &contractrepository.ArticleViewRecordReq{}
	}
	query := r.getClient(ctx).ArticleViewRecord.Query().Where(articleviewrecord.UserIDEQ(req.UserID)).Where(articleviewrecord.HasArticleWith(
		article.DeletedAtIsNil(),
		article.PublishStatusEQ(article.PublishStatusPublished),
		article.VisibilityEQ(article.VisibilityPublic),
		article.RestrictionEQ(article.RestrictionNone),
	))
	if req.ArticleID != nil {
		query = query.Where(articleviewrecord.ArticleIDEQ(*req.ArticleID))
	}
	if len(req.ArticleIDs) > 0 {
		query = query.Where(articleviewrecord.ArticleIDIn(req.ArticleIDs...))
	}
	return query
}

// model 将持久化浏览记录转换为领域模型。
func (*ArticleViewRecordRepo) model(record *gen.ArticleViewRecord) *model.ArticleViewRecord {
	return &model.ArticleViewRecord{ID: record.ID, ArticleID: record.ArticleID, UserID: record.UserID, ViewedAt: &record.ViewedAt}
}
