package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"

	"content/internal/biz/model"
	"content/internal/enum"
)

type ArticleSearchUsecase struct {
	articleRepo       contractrepository.ArticleRepo
	articleSearchRepo contractrepository.ArticleSearchRepo
	defaultPageSize   int
	maxPageSize       int
	minQueryRunes     int
	maxQueryRunes     int
}

func NewArticleSearchUsecase(
	articleRepo contractrepository.ArticleRepo,
	articleSearchRepo contractrepository.ArticleSearchRepo,
) *ArticleSearchUsecase {
	return &ArticleSearchUsecase{
		articleRepo:       articleRepo,
		articleSearchRepo: articleSearchRepo,
		defaultPageSize:   20,
		maxPageSize:       50,
		minQueryRunes:     2,
		maxQueryRunes:     128,
	}
}

type SearchPublicArticlesReq struct {
	Query             string
	Cursor            *string
	Size              int
	ExcludedAuthorIDs []int64
}

type SearchPublicArticlesResp struct {
	Rows       []*model.Article
	NextCursor *string
}

// SearchPublic 通过已配置的搜索后端执行公开文章字面量检索。
// 解析结果 ID 后重新检查文章可见性，避免并发变更使过期索引结果泄露。
func (u *ArticleSearchUsecase) SearchPublic(
	ctx context.Context,
	req *SearchPublicArticlesReq,
) (*SearchPublicArticlesResp, error) {
	if req == nil {
		req = &SearchPublicArticlesReq{}
	}
	query := strings.TrimSpace(req.Query)
	if !u.validQuery(query) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	cursor, err := u.decodeCursor(req.Cursor, query, req.ExcludedAuthorIDs)
	if err != nil {
		return nil, err
	}
	search, err := u.articleSearchRepo.SearchPublic(ctx, &contractrepository.SearchPublicArticlesReq{
		Query:             query,
		Cursor:            cursor,
		Size:              u.pageSize(req.Size),
		ExcludedAuthorIDs: req.ExcludedAuthorIDs,
	})
	if err != nil {
		return nil, err
	}
	articleIDs := make([]int64, 0, len(search.Rows))
	for _, row := range search.Rows {
		if row != nil && row.ArticleID > 0 {
			articleIDs = append(articleIDs, row.ArticleID)
		}
	}
	published := enum.ArticlePublishStatusPublished
	public := enum.ArticleVisibilityPublic
	articles, err := u.articleRepo.Map(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{
		ArticleIDs:    articleIDs,
		PublishStatus: &published,
		Visibility:    &public,
		Restrictions: []enum.ContentRestriction{
			enum.ContentRestrictionNone,
			enum.ContentRestrictionLocked,
		},
	}})
	if err != nil {
		return nil, err
	}
	result := &SearchPublicArticlesResp{Rows: make([]*model.Article, 0, len(search.Rows))}
	var last *contractrepository.ArticleSearchRow
	for _, row := range search.Rows {
		if row == nil {
			continue
		}
		last = row
		if article := articles[row.ArticleID]; article != nil {
			result.Rows = append(result.Rows, article)
		}
	}
	if search.HasMore && last != nil {
		result.NextCursor = u.encodeCursor(query, req.ExcludedAuthorIDs, &contractrepository.ArticleSearchCursor{
			Rank:        last.Rank,
			PublishedAt: last.PublishedAt,
			ArticleID:   last.ArticleID,
		})
	}
	return result, nil
}

type ArticleSearchCursorPayload struct {
	SortVersion        int       `json:"sort_version"`
	QueryHash          string    `json:"query_hash"`
	ExcludedAuthorHash string    `json:"excluded_author_hash"`
	Rank               int       `json:"rank"`
	PublishedAt        time.Time `json:"published_at"`
	ArticleID          int64     `json:"article_id"`
}

func (u *ArticleSearchUsecase) validQuery(query string) bool {
	length := len([]rune(query))
	return length >= u.minQueryRunes && length <= u.maxQueryRunes
}

func (u *ArticleSearchUsecase) pageSize(size int) int {
	if size <= 0 {
		return u.defaultPageSize
	}
	if size > u.maxPageSize {
		return u.maxPageSize
	}
	return size
}

func (u *ArticleSearchUsecase) decodeCursor(value *string, query string, excludedAuthorIDs []int64) (*contractrepository.ArticleSearchCursor, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	encoded, err := base64.RawURLEncoding.DecodeString(*value)
	if err != nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var cursor ArticleSearchCursorPayload
	if err = json.Unmarshal(encoded, &cursor); err != nil ||
		cursor.SortVersion != 3 ||
		cursor.QueryHash != u.queryHash(query) ||
		cursor.ExcludedAuthorHash != u.excludedAuthorHash(excludedAuthorIDs) ||
		cursor.Rank < 0 || cursor.Rank > 2 || cursor.ArticleID <= 0 || cursor.PublishedAt.IsZero() {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &contractrepository.ArticleSearchCursor{
		Rank:        cursor.Rank,
		PublishedAt: cursor.PublishedAt,
		ArticleID:   cursor.ArticleID,
	}, nil
}

func (u *ArticleSearchUsecase) encodeCursor(query string, excludedAuthorIDs []int64, cursor *contractrepository.ArticleSearchCursor) *string {
	if cursor == nil || cursor.ArticleID <= 0 || cursor.PublishedAt.IsZero() {
		return nil
	}
	encoded, err := json.Marshal(ArticleSearchCursorPayload{
		SortVersion:        3,
		QueryHash:          u.queryHash(query),
		ExcludedAuthorHash: u.excludedAuthorHash(excludedAuthorIDs),
		Rank:               cursor.Rank,
		PublishedAt:        cursor.PublishedAt.UTC(),
		ArticleID:          cursor.ArticleID,
	})
	if err != nil {
		return nil
	}
	value := base64.RawURLEncoding.EncodeToString(encoded)
	return &value
}

func (*ArticleSearchUsecase) excludedAuthorHash(userIDs []int64) string {
	values := append([]int64(nil), userIDs...)
	slices.Sort(values)
	encoded, err := json.Marshal(values)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(encoded)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (*ArticleSearchUsecase) queryHash(query string) string {
	sum := sha256.Sum256([]byte(query))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
