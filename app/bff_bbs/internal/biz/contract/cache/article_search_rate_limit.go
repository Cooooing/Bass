package cache

import (
	"context"
	"time"
)

type ArticleSearchRateLimitCache interface {
	Allow(ctx context.Context, req *ArticleSearchRateLimitReq) (bool, error)
}

type ArticleSearchRateLimitReq struct {
	Key    string
	Window time.Duration
	Limit  int64
}
