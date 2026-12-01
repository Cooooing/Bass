package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	utilent "common/pkg/util/ent"

	"content/internal/biz/model"
	"content/internal/data/gen"
	"content/internal/data/gen/commentactionrecord"
	"content/internal/enum"

	"github.com/samber/lo"
)

var _ contractrepository.CommentActionRecordRepo = (*CommentActionRecordRepo)(nil)

type CommentActionRecordRepo struct {
	db *gen.Client
}

func NewCommentActionRecordRepo(
	db *gen.Client,
) contractrepository.CommentActionRecordRepo {
	return &CommentActionRecordRepo{
		db: db,
	}
}

func (r *CommentActionRecordRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *CommentActionRecordRepo) Save(ctx context.Context, record *model.CommentActionRecord) (bool, error) {
	_, err := r.getClient(ctx).CommentActionRecord.Create().
		SetCommentID(record.CommentID).
		SetUserID(record.UserID).
		SetType(commentactionrecord.Type(record.Type)).
		SetNillablePoints(record.Points).
		SetStatus(commentactionrecord.Status(record.Status)).
		Save(ctx)
	if gen.IsConstraintError(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *CommentActionRecordRepo) TransitionStatus(ctx context.Context, req *contractrepository.CommentActionRecordReq, from enum.ContentActionStatus, to enum.ContentActionStatus) (bool, error) {
	update := r.getClient(ctx).CommentActionRecord.Update().Where(commentactionrecord.StatusEQ(commentactionrecord.Status(from)))
	if req.CommentID != nil {
		update.Where(commentactionrecord.CommentIDEQ(*req.CommentID))
	}
	if req.UserID != nil {
		update.Where(commentactionrecord.UserIDEQ(*req.UserID))
	}
	if req.Type != nil {
		update.Where(commentactionrecord.TypeEQ(commentactionrecord.Type(*req.Type)))
	}
	count, err := update.SetStatus(commentactionrecord.Status(to)).Save(ctx)
	return count == 1, err
}

func (r *CommentActionRecordRepo) Delete(ctx context.Context, req *contractrepository.CommentActionRecordDeleteReq) (int, error) {
	commentID := req.CommentID
	userID := req.UserID
	action := req.Action
	deleted, err := r.getClient(ctx).CommentActionRecord.Delete().
		Where(commentactionrecord.CommentIDEQ(commentID)).
		Where(commentactionrecord.UserIDEQ(userID)).
		Where(commentactionrecord.TypeEQ(commentactionrecord.Type(action))).
		Exec(ctx)
	if err != nil {
		return 0, err
	}
	return deleted, nil
}

func (r *CommentActionRecordRepo) Exist(ctx context.Context, req *contractrepository.CommentActionRecordReq) (bool, error) {
	query := r.getClient(ctx).CommentActionRecord.Query()
	query = r.getQuery(query, req)
	exist, err := query.Exist(ctx)
	if err != nil {
		return false, err
	}
	return exist, nil
}

func (r *CommentActionRecordRepo) Get(ctx context.Context, req *contractrepository.CommentActionRecordReq) (*model.CommentActionRecord, error) {
	query := r.getClient(ctx).CommentActionRecord.Query()
	query = r.getQuery(query, req)
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.CommentActionRecord{
		ID:        row.ID,
		CommentID: row.CommentID,
		UserID:    row.UserID,
		Type:      enum.CommentAction(row.Type), Points: row.Points, Status: enum.ContentActionStatus(row.Status),
	}, nil
}

func (r *CommentActionRecordRepo) List(ctx context.Context, req *contractrepository.CommentActionRecordReq) ([]*model.CommentActionRecord, error) {
	query := r.getClient(ctx).CommentActionRecord.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.CommentActionRecord, 0, len(list))
	for _, row := range list {
		rows = append(rows, &model.CommentActionRecord{
			ID:        row.ID,
			CommentID: row.CommentID,
			UserID:    row.UserID,
			Type:      enum.CommentAction(row.Type), Points: row.Points, Status: enum.ContentActionStatus(row.Status),
		})
	}
	return rows, nil
}

func (r *CommentActionRecordRepo) Map(ctx context.Context, req *contractrepository.CommentActionRecordReq) (map[int64]*model.CommentActionRecord, error) {
	listResp, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(listResp, func(item *model.CommentActionRecord) (int64, *model.CommentActionRecord) {
		return item.ID, item
	}), nil
}

func (r *CommentActionRecordRepo) Count(ctx context.Context, req *contractrepository.CommentActionRecordReq) (int, error) {
	query := r.getClient(ctx).CommentActionRecord.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CommentActionRecordRepo) Page(ctx context.Context, req *contractrepository.CommentActionRecordReq, pageReq *commonmodel.PageReq) (*contractrepository.CommentActionRecordPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).CommentActionRecord.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.CommentActionRecord, 0, len(list))
	for _, row := range list {
		rows = append(rows, &model.CommentActionRecord{
			ID:        row.ID,
			CommentID: row.CommentID,
			UserID:    row.UserID,
			Type:      enum.CommentAction(row.Type), Points: row.Points, Status: enum.ContentActionStatus(row.Status),
		})
	}
	return &contractrepository.CommentActionRecordPageResp{
		Rows: rows,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *CommentActionRecordRepo) getQuery(query *gen.CommentActionRecordQuery, req *contractrepository.CommentActionRecordReq) *gen.CommentActionRecordQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(commentactionrecord.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(commentactionrecord.IDIn(req.IDs...))
	}
	if req.CommentID != nil {
		query = query.Where(commentactionrecord.CommentIDEQ(*req.CommentID))
	}
	if len(req.CommentIDs) > 0 {
		query = query.Where(commentactionrecord.CommentIDIn(req.CommentIDs...))
	}
	if req.UserID != nil {
		query = query.Where(commentactionrecord.UserIDEQ(*req.UserID))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(commentactionrecord.UserIDIn(req.UserIDs...))
	}
	if req.Type != nil {
		query = query.Where(commentactionrecord.TypeEQ(commentactionrecord.Type(*req.Type)))
	}
	if len(req.Types) > 0 {
		dbTypes := lo.Map(req.Types, func(item enum.CommentAction, _ int) commentactionrecord.Type {
			return commentactionrecord.Type(item)
		})
		query = query.Where(commentactionrecord.TypeIn(dbTypes...))
	}
	if req.Status != nil {
		query = query.Where(commentactionrecord.StatusEQ(commentactionrecord.Status(*req.Status)))
	}
	return query
}
