package cache

import (
	"context"
	"time"

	"im/internal/biz/model"
)

// EmojiShareCache 保存短期分享快照，不能作为表情领域事实来源。
type EmojiShareCache interface {
	Save(ctx context.Context, token string, share *model.EmojiShare, ttl time.Duration) error
	Get(ctx context.Context, token string) (*model.EmojiShare, error)
}
