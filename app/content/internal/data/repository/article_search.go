package repository

import (
	"context"

	contractrepository "content/internal/biz/contract/repository"

	utilent "common/pkg/util/ent"

	"content/internal/data/gen"
	articleent "content/internal/data/gen/article"
	"content/internal/data/gen/predicate"
	"content/internal/enum"

	"entgo.io/ent/dialect/sql"
)

var _ contractrepository.ArticleSearchRepo = (*PostgresArticleSearchRepo)(nil)

// PostgresArticleSearchRepo 使用 PostgreSQL ILIKE 实现公开文章字面量搜索；
// 已部署的 pg_trgm GIN 索引加速查询，不改变领域搜索契约。
type PostgresArticleSearchRepo struct {
	db *gen.Client
}

func NewPostgresArticleSearchRepo(db *gen.Client) contractrepository.ArticleSearchRepo {
	return &PostgresArticleSearchRepo{db: db}
}

func (r *PostgresArticleSearchRepo) SearchPublic(
	ctx context.Context,
	req *contractrepository.SearchPublicArticlesReq,
) (*contractrepository.SearchPublicArticlesResp, error) {
	result := &contractrepository.SearchPublicArticlesResp{Rows: make([]*contractrepository.ArticleSearchRow, 0, req.Size+1)}
	// TODO: 当前为避免拼接 SQL 相关性排序而按匹配等级分批查询；待检索模型支持该排序后收敛为单次查询。
	for rank := range 3 {
		if req.Cursor != nil && rank < req.Cursor.Rank {
			continue
		}
		cursor := r.cursorForRank(req.Cursor, rank)
		rows, hasMore, err := r.searchRank(ctx, req, rank, cursor, req.Size+1-len(result.Rows))
		if err != nil {
			return nil, err
		}
		result.Rows = append(result.Rows, rows...)
		if hasMore || len(result.Rows) > req.Size {
			result.HasMore = true
			result.Rows = result.Rows[:req.Size]
			return result, nil
		}
	}
	return result, nil
}

func (r *PostgresArticleSearchRepo) searchRank(
	ctx context.Context,
	req *contractrepository.SearchPublicArticlesReq,
	rank int,
	cursor *contractrepository.ArticleSearchCursor,
	limit int,
) ([]*contractrepository.ArticleSearchRow, bool, error) {
	query := r.client(ctx).Article.Query().Where(
		articleent.DeletedAtIsNil(),
		articleent.PublishStatusEQ(articleent.PublishStatus(enum.ArticlePublishStatusPublished)),
		articleent.VisibilityEQ(articleent.Visibility(enum.ArticleVisibilityPublic)),
		articleent.RestrictionIn(
			articleent.Restriction(enum.ContentRestrictionNone),
			articleent.Restriction(enum.ContentRestrictionLocked),
		),
		articleent.PublishedAtNotNil(),
		r.rankPredicate(req.Query, rank),
	).Order(
		articleent.ByPublishedAt(sql.OrderDesc()),
		articleent.ByID(sql.OrderDesc()),
	)
	if len(req.ExcludedAuthorIDs) > 0 {
		query = query.Where(articleent.CreatedByNotIn(req.ExcludedAuthorIDs...))
	}
	if cursor != nil {
		query = query.Where(r.afterCursor(cursor))
	}
	articles, err := query.Limit(limit + 1).All(ctx)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(articles) > limit
	if hasMore {
		articles = articles[:limit]
	}
	rows := make([]*contractrepository.ArticleSearchRow, 0, len(articles))
	for _, article := range articles {
		rows = append(rows, &contractrepository.ArticleSearchRow{
			ArticleID:   article.ID,
			Rank:        rank,
			PublishedAt: *article.PublishedAt,
		})
	}
	return rows, hasMore, nil
}

func (r *PostgresArticleSearchRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (*PostgresArticleSearchRepo) cursorForRank(cursor *contractrepository.ArticleSearchCursor, rank int) *contractrepository.ArticleSearchCursor {
	if cursor == nil || cursor.Rank != rank {
		return nil
	}
	return cursor
}

func (*PostgresArticleSearchRepo) rankPredicate(query string, rank int) predicate.Article {
	titleContains := articleent.TitleContainsFold(query)
	switch rank {
	case 0:
		return articleent.TitleEQ(query)
	case 1:
		return articleent.And(titleContains, articleent.Not(articleent.TitleEQ(query)))
	default:
		return articleent.And(articleent.ContentContainsFold(query), articleent.Not(titleContains))
	}
}

func (*PostgresArticleSearchRepo) afterCursor(cursor *contractrepository.ArticleSearchCursor) predicate.Article {
	return articleent.Or(
		articleent.PublishedAtLT(cursor.PublishedAt),
		articleent.And(
			articleent.PublishedAtEQ(cursor.PublishedAt),
			articleent.IDLT(cursor.ArticleID),
		),
	)
}
