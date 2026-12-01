package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"time"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/biz/model"
	"content/internal/data/gen"
	articleent "content/internal/data/gen/article"
	"content/internal/data/gen/articlepinaudit"
	"content/internal/data/gen/predicate"
	"content/internal/enum"

	"entgo.io/ent/dialect/sql"
)

var _ contractrepository.ArticlePinAuditRepo = (*ArticlePinAuditRepo)(nil)

type ArticlePinAuditRepo struct{ db *gen.Client }

func NewArticlePinAuditRepo(db *gen.Client) contractrepository.ArticlePinAuditRepo {
	return &ArticlePinAuditRepo{db: db}
}

func (r *ArticlePinAuditRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *ArticlePinAuditRepo) Get(ctx context.Context, req *contractrepository.ArticlePinAuditReq) (*model.ArticlePinAudit, error) {
	row, err := r.query(ctx, req).Order(articlepinaudit.ByVersion(sql.OrderDesc())).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return articlePinAuditModel(row), nil
}

func (r *ArticlePinAuditRepo) List(ctx context.Context, req *contractrepository.ArticlePinAuditReq) ([]*model.ArticlePinAudit, error) {
	rows, err := r.query(ctx, req).Order(articlepinaudit.ByVersion(sql.OrderDesc())).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.models(rows), nil
}

func (r *ArticlePinAuditRepo) Map(ctx context.Context, req *contractrepository.ArticlePinAuditReq) (map[int64]*model.ArticlePinAudit, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ArticlePinAudit, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ArticlePinAuditRepo) Page(ctx context.Context, req *contractrepository.ArticlePinAuditReq, pageReq *commonmodel.PageReq) (*contractrepository.ArticlePinAuditPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(ctx, req).Order(articlepinaudit.ByVersion(sql.OrderDesc()))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.ArticlePinAuditPageResp{Rows: r.models(rows), Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *ArticlePinAuditRepo) Count(ctx context.Context, req *contractrepository.ArticlePinAuditReq) (int, error) {
	return r.query(ctx, req).Count(ctx)
}

func (r *ArticlePinAuditRepo) Exist(ctx context.Context, req *contractrepository.ArticlePinAuditReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *ArticlePinAuditRepo) GetLatest(ctx context.Context, articleID int64) (*model.ArticlePinAudit, error) {
	row, err := r.getClient(ctx).ArticlePinAudit.Query().Where(articlepinaudit.ArticleIDEQ(articleID)).Order(articlepinaudit.ByVersion(sql.OrderDesc())).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return articlePinAuditModel(row), nil
}

func (r *ArticlePinAuditRepo) Append(ctx context.Context, audit *model.ArticlePinAudit) (*model.ArticlePinAudit, error) {
	if audit == nil {
		return nil, nil
	}
	var duration *int64
	if audit.Duration != nil {
		value := int64(*audit.Duration)
		duration = &value
	}
	row, err := r.getClient(ctx).ArticlePinAudit.Create().
		SetArticleID(audit.ArticleID).
		SetVersion(audit.Version).
		SetPinRank(audit.PinRank).
		SetNillablePinnedAt(audit.PinnedAt).
		SetNillableDuration(duration).
		SetNillablePointsCost(audit.PointsCost).
		SetOperatorUserID(audit.OperatorUserID).
		SetNillableReason(audit.Reason).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return articlePinAuditModel(row), nil
}

func (r *ArticlePinAuditRepo) MapLatest(ctx context.Context, articleIDs []int64) (map[int64]*model.ArticlePinAudit, error) {
	result := make(map[int64]*model.ArticlePinAudit, len(articleIDs))
	if len(articleIDs) == 0 {
		return result, nil
	}
	type latestVersion struct {
		ArticleID int64 `json:"article_id"`
		Version   int64 `json:"version"`
	}
	var versions []latestVersion
	if err := r.getClient(ctx).ArticlePinAudit.Query().
		Where(articlepinaudit.ArticleIDIn(articleIDs...)).
		GroupBy(articlepinaudit.FieldArticleID).
		Aggregate(gen.As(gen.Max(articlepinaudit.FieldVersion), articlepinaudit.FieldVersion)).
		Scan(ctx, &versions); err != nil {
		return nil, err
	}
	predicates := make([]predicate.ArticlePinAudit, 0, len(versions))
	for _, version := range versions {
		predicates = append(predicates, articlepinaudit.And(
			articlepinaudit.ArticleIDEQ(version.ArticleID),
			articlepinaudit.VersionEQ(version.Version),
		))
	}
	if len(predicates) == 0 {
		return result, nil
	}
	rows, err := r.getClient(ctx).ArticlePinAudit.Query().Where(articlepinaudit.Or(predicates...)).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ArticleID] = articlePinAuditModel(row)
	}
	return result, nil
}

// query 构建置顶审计记录的标准过滤条件。
func (r *ArticlePinAuditRepo) query(ctx context.Context, req *contractrepository.ArticlePinAuditReq) *gen.ArticlePinAuditQuery {
	query := r.getClient(ctx).ArticlePinAudit.Query()
	if req == nil {
		return query
	}
	if req.ArticleID != nil {
		query = query.Where(articlepinaudit.ArticleIDEQ(*req.ArticleID))
	}
	if len(req.ArticleIDs) > 0 {
		query = query.Where(articlepinaudit.ArticleIDIn(req.ArticleIDs...))
	}
	return query
}

// models 将审计持久化记录转换为领域模型。
func (*ArticlePinAuditRepo) models(rows []*gen.ArticlePinAudit) []*model.ArticlePinAudit {
	result := make([]*model.ArticlePinAudit, 0, len(rows))
	for _, row := range rows {
		result = append(result, articlePinAuditModel(row))
	}
	return result
}

func (r *ArticlePinAuditRepo) CountCurrentAuthorPins(ctx context.Context, authorID int64) (int, error) {
	currentAudit := sql.Table(articlepinaudit.Table).As("current_pin_audit")
	newerAudit := sql.Table(articlepinaudit.Table).As("newer_pin_audit")
	query := r.getClient(ctx).Article.Query().Where(
		articleent.CreatedByEQ(authorID),
		articleent.DeletedAtIsNil(),
		articleent.IsPinned(true),
		articleent.PinStartedAtNotNil(),
		articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusPublished)),
		articleent.VisibilityEQ(articleent.Visibility(enum.ArticleVisibilityPublic)),
		articleent.RestrictionEQ(articleent.Restriction(enum.ContentRestrictionNone)),
		func(selector *sql.Selector) {
			newer := sql.Select().From(newerAudit).Where(sql.And(
				sql.ColumnsEQ(newerAudit.C(articlepinaudit.FieldArticleID), currentAudit.C(articlepinaudit.FieldArticleID)),
				sql.ColumnsGT(newerAudit.C(articlepinaudit.FieldVersion), currentAudit.C(articlepinaudit.FieldVersion)),
			))
			current := sql.Select().From(currentAudit).Where(sql.And(
				sql.ColumnsEQ(currentAudit.C(articlepinaudit.FieldArticleID), selector.C(articleent.FieldID)),
				sql.NotNull(currentAudit.C(articlepinaudit.FieldDuration)),
				sql.NotNull(currentAudit.C(articlepinaudit.FieldPointsCost)),
				sql.NotExists(newer),
			))
			selector.Where(sql.Exists(current))
		},
	)
	return query.Count(ctx)
}

func articlePinAuditModel(row *gen.ArticlePinAudit) *model.ArticlePinAudit {
	if row == nil {
		return nil
	}
	var duration *time.Duration
	if row.Duration != nil {
		value := time.Duration(*row.Duration)
		duration = &value
	}
	return &model.ArticlePinAudit{ID: row.ID, ArticleID: row.ArticleID, Version: row.Version, PinRank: row.PinRank, PinnedAt: row.PinnedAt, Duration: duration, PointsCost: row.PointsCost, OperatorUserID: row.OperatorUserID, Reason: row.Reason, CreatedAt: row.CreatedAt}
}
