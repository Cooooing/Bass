package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"time"

	contractrepository "user/internal/biz/contract/repository"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/livenessrecord"
	"user/internal/enum"
)

var _ contractrepository.LivenessRecordRepo = (*LivenessRecordRepo)(nil)

type LivenessRecordRepo struct{ db *gen.Client }

func NewLivenessRecordRepo(db *gen.Client) contractrepository.LivenessRecordRepo {
	return &LivenessRecordRepo{db: db}
}
func (r *LivenessRecordRepo) client(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}
func (r *LivenessRecordRepo) Get(ctx context.Context, req *contractrepository.LivenessRecordReq) (*model.LivenessRecord, error) {
	row, err := r.query(ctx, req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}
func (r *LivenessRecordRepo) List(ctx context.Context, req *contractrepository.LivenessRecordReq) ([]*model.LivenessRecord, error) {
	rows, err := r.query(ctx, req).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.LivenessRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	return result, nil
}
func (r *LivenessRecordRepo) Map(ctx context.Context, req *contractrepository.LivenessRecordReq) (map[int64]*model.LivenessRecord, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.LivenessRecord, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}
func (r *LivenessRecordRepo) Page(ctx context.Context, req *contractrepository.LivenessRecordReq, pageReq *commonmodel.PageReq) (*contractrepository.LivenessRecordPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	rows, err := r.query(ctx, req).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.LivenessRecord, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.model(row))
	}
	total, err := r.query(ctx, req).Count(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.LivenessRecordPageResp{Rows: result, Page: commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}
func (r *LivenessRecordRepo) Count(ctx context.Context, req *contractrepository.LivenessRecordReq) (int, error) {
	return r.query(ctx, req).Count(ctx)
}
func (r *LivenessRecordRepo) Exist(ctx context.Context, req *contractrepository.LivenessRecordReq) (bool, error) {
	return r.query(ctx, req).Exist(ctx)
}
func (r *LivenessRecordRepo) query(ctx context.Context, req *contractrepository.LivenessRecordReq) *gen.LivenessRecordQuery {
	query := r.client(ctx).LivenessRecord.Query()
	if req != nil {
		if req.ID != nil {
			query = query.Where(livenessrecord.IDEQ(*req.ID))
		}
		if req.UserID != nil {
			query = query.Where(livenessrecord.UserIDEQ(*req.UserID))
		}
		if len(req.UserIDs) > 0 {
			query = query.Where(livenessrecord.UserIDIn(req.UserIDs...))
		}
		if req.Date != nil {
			query = query.Where(livenessrecord.DateEQ(*req.Date))
		}
	}
	return query.Order(gen.Desc(livenessrecord.FieldDate))
}
func (r *LivenessRecordRepo) Save(ctx context.Context, item *model.LivenessRecord) (*model.LivenessRecord, error) {
	client := r.client(ctx)
	old, err := r.Get(ctx, &contractrepository.LivenessRecordReq{UserID: &item.UserID, Date: item.Date})
	if err != nil {
		return nil, err
	}
	if old != nil {
		return old, nil
	}
	row, err := client.LivenessRecord.Create().SetUserID(item.UserID).SetDate(*item.Date).SetScore(item.Score).SetRewardStatus(livenessrecord.RewardStatus(item.RewardStatus)).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}
func (r *LivenessRecordRepo) UpdateRewardStatus(ctx context.Context, id int64, status enum.LivenessRewardStatus, claimedAt *time.Time) (*model.LivenessRecord, error) {
	update := r.client(ctx).LivenessRecord.Update().Where(livenessrecord.IDEQ(id)).SetRewardStatus(livenessrecord.RewardStatus(status))
	if claimedAt != nil {
		update.SetClaimedAt(*claimedAt)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, nil
	}
	row, err := r.client(ctx).LivenessRecord.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return r.model(row), nil
}
func (r *LivenessRecordRepo) model(row *gen.LivenessRecord) *model.LivenessRecord {
	return &model.LivenessRecord{ID: row.ID, UserID: row.UserID, Date: new(row.Date), Score: row.Score, RewardStatus: enum.LivenessRewardStatus(row.RewardStatus), ClaimedAt: row.ClaimedAt}
}
