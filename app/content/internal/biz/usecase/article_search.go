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
	queryRunes := len([]rune(query))
	if queryRunes < u.minQueryRunes || queryRunes > u.maxQueryRunes {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	cursor, err := u.decodeCursor(req.Cursor, query, req.ExcludedAuthorIDs)
	if err != nil {
		return nil, err
	}
	pageSize := req.Size
	if pageSize <= 0 {
		pageSize = u.defaultPageSize
	} else if pageSize > u.maxPageSize {
		pageSize = u.maxPageSize
	}
	search, err := u.articleSearchRepo.SearchPublic(ctx, &contractrepository.SearchPublicArticlesReq{
		Query:             query,
		Cursor:            cursor,
		Size:              pageSize,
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

func (u *ArticleSearchUsecase) decodeCursor(value *string, query string, excludedAuthorIDs []int64) (*contractrepository.ArticleSearchCursor, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	encoded, err := base64.RawURLEncoding.DecodeString(*value)
	if err != nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var cursor ArticleSearchCursorPayload
	queryHash := sha256.Sum256([]byte(query))
	expectedQueryHash := base64.RawURLEncoding.EncodeToString(queryHash[:])
	excludedAuthorIDs = append([]int64(nil), excludedAuthorIDs...)
	slices.Sort(excludedAuthorIDs)
	excludedAuthors, err := json.Marshal(excludedAuthorIDs)
	if err != nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	excludedAuthorHash := sha256.Sum256(excludedAuthors)
	expectedExcludedAuthorHash := base64.RawURLEncoding.EncodeToString(excludedAuthorHash[:])
	if err = json.Unmarshal(encoded, &cursor); err != nil ||
		cursor.SortVersion != 3 ||
		cursor.QueryHash != expectedQueryHash ||
		cursor.ExcludedAuthorHash != expectedExcludedAuthorHash ||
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
	queryHash := sha256.Sum256([]byte(query))
	queryHashValue := base64.RawURLEncoding.EncodeToString(queryHash[:])
	excludedAuthorIDs = append([]int64(nil), excludedAuthorIDs...)
	slices.Sort(excludedAuthorIDs)
	excludedAuthors, err := json.Marshal(excludedAuthorIDs)
	if err != nil {
		return nil
	}
	excludedAuthorHash := sha256.Sum256(excludedAuthors)
	excludedAuthorHashValue := base64.RawURLEncoding.EncodeToString(excludedAuthorHash[:])
	encoded, err := json.Marshal(ArticleSearchCursorPayload{
		SortVersion:        3,
		QueryHash:          queryHashValue,
		ExcludedAuthorHash: excludedAuthorHashValue,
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
