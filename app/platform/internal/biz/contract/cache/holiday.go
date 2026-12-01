package cache

import (
	"context"

	"platform/internal/biz/model"
)

// HolidayConfigCacheRepo 将整年节假日配置缓存到外部存储，跨实例共享一份。
type HolidayConfigCacheRepo interface {
	Get(ctx context.Context, year int) (*model.HolidayConfigCache, error)
	// SetIfFresher 只在缓存缺失或已有数据更旧时写入。
	SetIfFresher(ctx context.Context, year int, cache *model.HolidayConfigCache) error
}
