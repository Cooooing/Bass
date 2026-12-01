package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"errors"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	utilent "common/pkg/util/ent"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/banrecord"
)

var _ contractrepository.BanRecordRepo = (*BanRecordRepo)(nil)

type BanRecordRepo struct {
	db *gen.Client
}

func NewBanRecordRepo(
	db *gen.Client,
) contractrepository.BanRecordRepo {
	return &BanRecordRepo{
		db: db,
	}
}

func (r *BanRecordRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *BanRecordRepo) Create(ctx context.Context, record *model.BanRecord) (*model.BanRecord, error) {
	if record == nil || record.StartedAt == nil {
		return nil, errors.New("ban record started_at is required")
	}
	create := r.getClient(ctx).BanRecord.Create().
		SetUserID(record.UserID).
		SetOperatorID(record.OperatorID).
		SetOperatorRealm(banrecord.OperatorRealm(record.OperatorRealm)).
		SetReason(record.Reason).
		SetRemark(record.Remark).
		SetStartedAt(*record.StartedAt).
		SetNillableBannedUntil(record.BannedUntil)
	row, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.banRecord(row), nil
}

func (r *BanRecordRepo) Get(ctx context.Context, req *contractrepository.BanRecordReq) (*model.BanRecord, error) {
	row, err := r.query(ctx, req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.banRecord(row), nil
}

func (r *BanRecordRepo) List(ctx context.Context, req *contractrepository.BanRecordReq) ([]*model.BanRecord, error) {
	rows, err := r.query(ctx, req).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.BanRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.banRecord(row))
	}
	return result, nil
}

func (r *BanRecordRepo) Map(ctx context.Context, req *contractrepository.BanRecordReq) (map[int64]*model.BanRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.BanRecord, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *BanRecordRepo) Page(ctx context.Context, req *contractrepository.BanRecordReq, pageReq *commonmodel.PageReq) (*contractrepository.BanRecordPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	rows, err := r.query(ctx, req).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.BanRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.banRecord(row))
	}
	total, err := r.query(ctx, req).Count(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.BanRecordPageResp{Rows: result, Page: commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *BanRecordRepo) Count(ctx context.Context, req *contractrepository.BanRecordReq) (int, error) {
	return r.query(ctx, req).Count(ctx)
}

func (r *BanRecordRepo) Exist(ctx context.Context, req *contractrepository.BanRecordReq) (bool, error) {
	return r.query(ctx, req).Exist(ctx)
}

func (r *BanRecordRepo) query(ctx context.Context, req *contractrepository.BanRecordReq) *gen.BanRecordQuery {
	query := r.getClient(ctx).BanRecord.Query().Order(gen.Desc(banrecord.FieldCreatedAt))
	if req != nil {
		if req.ID != nil {
			query = query.Where(banrecord.ID(*req.ID))
		}
		if req.UserID != nil {
			query = query.Where(banrecord.UserID(*req.UserID))
		}
	}
	return query
}

func (r *BanRecordRepo) LatestByUserID(ctx context.Context, userID int64) (*model.BanRecord, error) {
	row, err := r.getClient(ctx).BanRecord.Query().Where(banrecord.UserID(userID)).Order(gen.Desc(banrecord.FieldCreatedAt)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.banRecord(row), nil
}

func (r *BanRecordRepo) banRecord(row *gen.BanRecord) *model.BanRecord {
	if row == nil {
		return nil
	}
	return &model.BanRecord{
		ID:            row.ID,
		UserID:        row.UserID,
		OperatorID:    row.OperatorID,
		OperatorRealm: commonenum.LoginRealm(row.OperatorRealm),
		Reason:        row.Reason,
		Remark:        row.Remark,
		StartedAt:     new(row.StartedAt),
		BannedUntil:   row.BannedUntil,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}
