package rpc

import (
	"context"

	"platform/internal/biz/model"
)

// HolidayClient 封装外部节假日数据源，返回与具体供应商无关的整年节假日配置。
type HolidayClient interface {
	FetchYear(ctx context.Context, year int) (map[string]*model.HolidayEntry, error)
}
