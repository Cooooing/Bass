package repo

import (
	"context"
	"time"
)

type DelayedTaskClient interface {
	RegisterPublishScheduledArticle(ctx context.Context, articleID int64, authorUserID int64, publishAt time.Time) error
	CancelPublishScheduledArticle(ctx context.Context, articleID int64) error
	RegisterLotteryDraw(ctx context.Context, articleID int64, drawAt time.Time) error
	RegisterPollFinish(ctx context.Context, articleID int64, endsAt time.Time) error
	RegisterExpireArticlePin(ctx context.Context, articleID, version int64, expiresAt time.Time) error
}
