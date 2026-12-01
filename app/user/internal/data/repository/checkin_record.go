package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "user/internal/biz/contract/repository"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/checkinrecord"
	"user/internal/enum"
)

var _ contractrepository.CheckinRecordRepo = (*CheckinRecordRepo)(nil)

type CheckinRecordRepo struct {
	db *gen.Client
}

func NewCheckinRecordRepo(
	db *gen.Client,
) contractrepository.CheckinRecordRepo {
	return &CheckinRecordRepo{
		db: db,
	}
}

func (r *CheckinRecordRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *CheckinRecordRepo) Get(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (*model.CheckinRecord, error) {
	record, err := r.get(ctx, req)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (r *CheckinRecordRepo) List(ctx context.Context, req *contractrepository.CheckinRecordGetReq) ([]*model.CheckinRecord, error) {
	rows, err := r.list(ctx, req)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *CheckinRecordRepo) Map(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (map[int64]*model.CheckinRecord, error) {
	rows, err := r.mapRows(ctx, req)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *CheckinRecordRepo) Count(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (int, error) {
	count, err := r.count(ctx, req)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CheckinRecordRepo) Page(ctx context.Context, req *contractrepository.CheckinRecordGetReq, page *commonmodel.PageReq) (*contractrepository.CheckinRecordPageResp, error) {
	rows, pageResp, err := r.page(ctx, page, req)
	if err != nil {
		return nil, err
	}
	resp := commonmodel.PageResp{}
	if pageResp != nil {
		resp = commonmodel.PageResp{
			Total: pageResp.Total,
			Page:  pageResp.Page,
			Size:  pageResp.Size,
		}
	}
	return &contractrepository.CheckinRecordPageResp{
		Rows: rows,
		Page: resp,
	}, nil
}

func (r *CheckinRecordRepo) Upsert(ctx context.Context, record *model.CheckinRecord) (*model.CheckinRecord, error) {
	record, err := r.upsertRecord(ctx, record)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (r *CheckinRecordRepo) Exist(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).CheckinRecord.Query(), req).Exist(ctx)
}

func (r *CheckinRecordRepo) DeleteByIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.getClient(ctx).CheckinRecord.Delete().Where(checkinrecord.IDIn(ids...)).Exec(ctx)
	return err
}

func (r *CheckinRecordRepo) get(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (*model.CheckinRecord, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinRecord.Query()
	query = r.getQuery(query, req)
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.CheckinRecord{
		ID:            row.ID,
		UserID:        row.UserID,
		Date:          new(row.Date),
		Status:        enum.CheckinStatus(row.Status),
		CheckinPoints: new(row.CheckinPoints),
		StreakPoints:  new(row.StreakPoints),
		CheckedAt:     row.CheckedAt,
	}, nil
}

func (r *CheckinRecordRepo) list(ctx context.Context, req *contractrepository.CheckinRecordGetReq) ([]*model.CheckinRecord, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinRecord.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.CheckinRecord, 0, len(list))
	for _, row := range list {
		result = append(result, &model.CheckinRecord{
			ID:            row.ID,
			UserID:        row.UserID,
			Date:          new(row.Date),
			Status:        enum.CheckinStatus(row.Status),
			CheckinPoints: new(row.CheckinPoints),
			StreakPoints:  new(row.StreakPoints),
			CheckedAt:     row.CheckedAt,
		})
	}
	return result, nil
}

func (r *CheckinRecordRepo) mapRows(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (map[int64]*model.CheckinRecord, error) {
	list, err := r.list(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.CheckinRecord, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *CheckinRecordRepo) count(ctx context.Context, req *contractrepository.CheckinRecordGetReq) (int, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinRecord.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *CheckinRecordRepo) page(ctx context.Context, page *commonmodel.PageReq, req *contractrepository.CheckinRecordGetReq) ([]*model.CheckinRecord, *commonmodel.PageResp, error) {
	tx := r.getClient(ctx)
	page = commonmodel.NormalizePage(page)
	query := tx.CheckinRecord.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	list, err := query.
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}
	result := make([]*model.CheckinRecord, 0, len(list))
	for _, row := range list {
		result = append(result, &model.CheckinRecord{
			ID:            row.ID,
			UserID:        row.UserID,
			Date:          new(row.Date),
			Status:        enum.CheckinStatus(row.Status),
			CheckinPoints: new(row.CheckinPoints),
			StreakPoints:  new(row.StreakPoints),
			CheckedAt:     row.CheckedAt,
		})
	}
	return result, &commonmodel.PageResp{
		Total: int64(total),
		Page:  page.Page,
		Size:  page.Size,
	}, nil
}

func (r *CheckinRecordRepo) upsertRecord(ctx context.Context, record *model.CheckinRecord) (*model.CheckinRecord, error) {
	tx := r.getClient(ctx)
	existing, err := tx.CheckinRecord.Query().
		Where(checkinrecord.UserID(record.UserID)).
		Where(checkinrecord.DateEQ(*record.Date)).
		Only(ctx)
	if err != nil && !gen.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		update := tx.CheckinRecord.Update().Where(checkinrecord.IDEQ(existing.ID)).SetStatus(checkinrecord.Status(record.Status))
		if record.CheckinPoints != nil {
			update.SetCheckinPoints(*record.CheckinPoints)
		}
		if record.StreakPoints != nil {
			update.SetStreakPoints(*record.StreakPoints)
		}
		if record.CheckedAt != nil {
			update.SetCheckedAt(*record.CheckedAt)
		}
		count, err := update.Save(ctx)
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, nil
		}
		return r.get(ctx, &contractrepository.CheckinRecordGetReq{ID: &existing.ID})
	}
	create := tx.CheckinRecord.Create().
		SetUserID(record.UserID).
		SetDate(*record.Date).
		SetStatus(checkinrecord.Status(record.Status))
	if record.CheckinPoints != nil {
		create.SetCheckinPoints(*record.CheckinPoints)
	}
	if record.StreakPoints != nil {
		create.SetStreakPoints(*record.StreakPoints)
	}
	if record.CheckedAt != nil {
		create.SetCheckedAt(*record.CheckedAt)
	}
	saved, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.CheckinRecord{
		ID:            saved.ID,
		UserID:        saved.UserID,
		Date:          new(saved.Date),
		Status:        enum.CheckinStatus(saved.Status),
		CheckinPoints: new(saved.CheckinPoints),
		StreakPoints:  new(saved.StreakPoints),
		CheckedAt:     saved.CheckedAt,
	}, nil
}

func (r *CheckinRecordRepo) getQuery(query *gen.CheckinRecordQuery, req *contractrepository.CheckinRecordGetReq) *gen.CheckinRecordQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(checkinrecord.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(checkinrecord.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(checkinrecord.UserID(*req.UserID))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(checkinrecord.UserIDIn(req.UserIDs...))
	}
	if req.Date != nil {
		query = query.Where(checkinrecord.DateEQ(*req.Date))
	}
	return query
}
