package repository

import (
	"context"
	"time"

	"platform/internal/biz/model"
)

// HolidayRepo 管理按自然日持久化的节假日状态。
type HolidayRepo interface {
	GetByDate(ctx context.Context, date time.Time) (*model.HolidayInfo, error)
	Upsert(ctx context.Context, info *model.HolidayInfo) (*model.HolidayInfo, error)
}
