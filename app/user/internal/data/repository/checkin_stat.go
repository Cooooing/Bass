package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "user/internal/biz/contract/repository"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/checkinstat"
)

var _ contractrepository.CheckinStatRepo = (*CheckinStatRepo)(nil)

type CheckinStatRepo struct {
	db *gen.Client
}

func NewCheckinStatRepo(
	db *gen.Client,
) contractrepository.CheckinStatRepo {
	return &CheckinStatRepo{
		db: db,
	}
}

func (r *CheckinStatRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *CheckinStatRepo) Get(ctx context.Context, req *contractrepository.CheckinStatGetReq) (*model.CheckinStat, error) {
	stat, err := r.get(ctx, req)
	if err != nil {
		return nil, err
	}
	return stat, nil
}

func (r *CheckinStatRepo) List(ctx context.Context, req *contractrepository.CheckinStatGetReq) ([]*model.CheckinStat, error) {
	rows, err := r.list(ctx, req)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *CheckinStatRepo) Map(ctx context.Context, req *contractrepository.CheckinStatGetReq) (map[int64]*model.CheckinStat, error) {
	rows, err := r.mapRows(ctx, req)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *CheckinStatRepo) Count(ctx context.Context, req *contractrepository.CheckinStatGetReq) (int, error) {
	count, err := r.count(ctx, req)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CheckinStatRepo) Page(ctx context.Context, req *contractrepository.CheckinStatGetReq, page *commonmodel.PageReq) (*contractrepository.CheckinStatPageResp, error) {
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
	return &contractrepository.CheckinStatPageResp{
		Rows: rows,
		Page: resp,
	}, nil
}

func (r *CheckinStatRepo) Upsert(ctx context.Context, stat *model.CheckinStat) (*model.CheckinStat, error) {
	stat, err := r.upsertStat(ctx, stat)
	if err != nil {
		return nil, err
	}
	return stat, nil
}

func (r *CheckinStatRepo) Exist(ctx context.Context, req *contractrepository.CheckinStatGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).CheckinStat.Query(), req).Exist(ctx)
}

func (r *CheckinStatRepo) DeleteByIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.getClient(ctx).CheckinStat.Delete().Where(checkinstat.IDIn(ids...)).Exec(ctx)
	return err
}

func (r *CheckinStatRepo) get(ctx context.Context, req *contractrepository.CheckinStatGetReq) (*model.CheckinStat, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinStat.Query()
	query = r.getQuery(query, req)
	s, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.CheckinStat{
		ID:            s.ID,
		UserID:        s.UserID,
		CurrentStreak: new(s.CurrentStreak),
		LongestStreak: new(s.LongestStreak),
	}, nil
}

func (r *CheckinStatRepo) list(ctx context.Context, req *contractrepository.CheckinStatGetReq) ([]*model.CheckinStat, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinStat.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.CheckinStat, 0, len(list))
	for _, s := range list {
		result = append(result, &model.CheckinStat{
			ID:            s.ID,
			UserID:        s.UserID,
			CurrentStreak: new(s.CurrentStreak),
			LongestStreak: new(s.LongestStreak),
		})
	}
	return result, nil
}

func (r *CheckinStatRepo) mapRows(ctx context.Context, req *contractrepository.CheckinStatGetReq) (map[int64]*model.CheckinStat, error) {
	list, err := r.list(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.CheckinStat, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *CheckinStatRepo) count(ctx context.Context, req *contractrepository.CheckinStatGetReq) (int, error) {
	tx := r.getClient(ctx)
	query := tx.CheckinStat.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *CheckinStatRepo) page(ctx context.Context, page *commonmodel.PageReq, req *contractrepository.CheckinStatGetReq) ([]*model.CheckinStat, *commonmodel.PageResp, error) {
	tx := r.getClient(ctx)
	page = commonmodel.NormalizePage(page)
	query := tx.CheckinStat.Query()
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
	result := make([]*model.CheckinStat, 0, len(list))
	for _, s := range list {
		result = append(result, &model.CheckinStat{
			ID:            s.ID,
			UserID:        s.UserID,
			CurrentStreak: new(s.CurrentStreak),
			LongestStreak: new(s.LongestStreak),
		})
	}
	return result, &commonmodel.PageResp{
		Total: int64(total),
		Page:  page.Page,
		Size:  page.Size,
	}, nil
}

func (r *CheckinStatRepo) upsertStat(ctx context.Context, stat *model.CheckinStat) (*model.CheckinStat, error) {
	existing, err := r.get(ctx, &contractrepository.CheckinStatGetReq{
		UserID: &stat.UserID,
	})
	if err != nil {
		return nil, err
	}
	if existing == nil {
		tx := r.getClient(ctx)
		create := tx.CheckinStat.Create().
			SetUserID(stat.UserID)
		if stat.CurrentStreak != nil {
			create.SetCurrentStreak(*stat.CurrentStreak)
		}
		if stat.LongestStreak != nil {
			create.SetLongestStreak(*stat.LongestStreak)
		}
		saved, err := create.Save(ctx)
		if err != nil {
			return nil, err
		}
		return &model.CheckinStat{
			ID:            saved.ID,
			UserID:        saved.UserID,
			CurrentStreak: new(saved.CurrentStreak),
			LongestStreak: new(saved.LongestStreak),
		}, nil
	}
	if stat.CurrentStreak == nil && stat.LongestStreak == nil {
		return existing, nil
	}
	stat.ID = existing.ID
	tx := r.getClient(ctx)
	update := tx.CheckinStat.Update().Where(checkinstat.IDEQ(stat.ID))
	if stat.CurrentStreak != nil {
		update.SetCurrentStreak(*stat.CurrentStreak)
	}
	if stat.LongestStreak != nil {
		update.SetLongestStreak(*stat.LongestStreak)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, nil
	}
	return r.get(ctx, &contractrepository.CheckinStatGetReq{ID: &stat.ID})
}

func (r *CheckinStatRepo) getQuery(query *gen.CheckinStatQuery, req *contractrepository.CheckinStatGetReq) *gen.CheckinStatQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(checkinstat.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(checkinstat.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(checkinstat.UserID(*req.UserID))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(checkinstat.UserIDIn(req.UserIDs...))
	}
	return query
}
