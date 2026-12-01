package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "im/internal/biz/contract/repository"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/globalchatmute"
)

type GlobalChatMuteRepo struct{ db *gen.Client }

func NewGlobalChatMuteRepo(db *gen.Client) contractrepository.GlobalChatMuteRepo {
	return &GlobalChatMuteRepo{db: db}
}

func (r *GlobalChatMuteRepo) Get(ctx context.Context, req *contractrepository.GlobalChatMuteReq) (*model.GlobalChatMute, error) {
	row, err := r.query(r.db.GlobalChatMute.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.GlobalChatMute{UserID: row.UserID, MutedUntil: row.MutedUntil, Reason: row.Reason, OperatorUserID: row.OperatorUserID}, nil
}

func (r *GlobalChatMuteRepo) List(ctx context.Context, req *contractrepository.GlobalChatMuteReq) ([]*model.GlobalChatMute, error) {
	rows, err := r.query(r.db.GlobalChatMute.Query(), req).Order(globalchatmute.ByUserID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatMute, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.GlobalChatMute{UserID: row.UserID, MutedUntil: row.MutedUntil, Reason: row.Reason, OperatorUserID: row.OperatorUserID})
	}
	return result, nil
}

func (r *GlobalChatMuteRepo) Map(ctx context.Context, req *contractrepository.GlobalChatMuteReq) (map[int64]*model.GlobalChatMute, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.GlobalChatMute, len(rows))
	for _, row := range rows {
		result[row.UserID] = row
	}
	return result, nil
}

func (r *GlobalChatMuteRepo) Page(ctx context.Context, req *contractrepository.GlobalChatMuteReq, pageReq *commonmodel.PageReq) (*contractrepository.GlobalChatMutePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.db.GlobalChatMute.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(globalchatmute.ByUserID()).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatMute, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.GlobalChatMute{UserID: row.UserID, MutedUntil: row.MutedUntil, Reason: row.Reason, OperatorUserID: row.OperatorUserID})
	}
	return &contractrepository.GlobalChatMutePageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *GlobalChatMuteRepo) Count(ctx context.Context, req *contractrepository.GlobalChatMuteReq) (int, error) {
	return r.query(r.db.GlobalChatMute.Query(), req).Count(ctx)
}

func (r *GlobalChatMuteRepo) Exist(ctx context.Context, req *contractrepository.GlobalChatMuteReq) (bool, error) {
	return r.query(r.db.GlobalChatMute.Query(), req).Exist(ctx)
}

func (r *GlobalChatMuteRepo) query(query *gen.GlobalChatMuteQuery, req *contractrepository.GlobalChatMuteReq) *gen.GlobalChatMuteQuery {
	if req == nil {
		return query
	}
	if req.UserID != nil {
		query = query.Where(globalchatmute.UserIDEQ(*req.UserID))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(globalchatmute.UserIDIn(req.UserIDs...))
	}
	return query
}

func (r *GlobalChatMuteRepo) Save(ctx context.Context, item *model.GlobalChatMute) error {
	return r.db.GlobalChatMute.Create().SetUserID(item.UserID).SetMutedUntil(item.MutedUntil).SetNillableReason(item.Reason).SetOperatorUserID(item.OperatorUserID).OnConflictColumns(globalchatmute.FieldUserID).UpdateNewValues().Exec(ctx)
}

func (r *GlobalChatMuteRepo) Delete(ctx context.Context, userID int64) error {
	_, err := r.db.GlobalChatMute.Delete().Where(globalchatmute.UserIDEQ(userID)).Exec(ctx)
	return err
}
