package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"economy/internal/biz/model"
	"economy/internal/enum"
)

type RecordRepo interface {
	Save(ctx context.Context, record *model.Record) (*model.Record, error)
	Get(ctx context.Context, req *RecordGetReq) (*model.Record, error)
	List(ctx context.Context, req *RecordGetReq) ([]*model.Record, error)
	Map(ctx context.Context, req *RecordGetReq) (map[int64]*model.Record, error)
	Count(ctx context.Context, req *RecordGetReq) (int, error)
	Exist(ctx context.Context, req *RecordGetReq) (bool, error)
	Page(ctx context.Context, req *RecordGetReq, page *commonmodel.PageReq) (*RecordPageResp, error)
}

type RecordGetReq struct {
	ID             *int64
	IDs            []int64
	TransactionNo  *string
	IdempotencyKey *string
	UserID         *int64
	UserIDs        []int64
	RecordType     *enum.EconomyRecordType
	Direction      *enum.EconomyRecordDirection
}

type RecordPageResp struct {
	Rows []*model.Record
	Page *commonmodel.PageResp
}
