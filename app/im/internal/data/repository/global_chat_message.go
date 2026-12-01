package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	contractrepository "im/internal/biz/contract/repository"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/globalchatmessage"
	"im/internal/enum"
)

type GlobalChatMessageRepo struct{ db *gen.Client }

func NewGlobalChatMessageRepo(db *gen.Client) contractrepository.GlobalChatMessageRepo {
	return &GlobalChatMessageRepo{db: db}
}

func (r *GlobalChatMessageRepo) Get(ctx context.Context, req *contractrepository.GlobalChatMessageReq) (*model.GlobalChatMessage, error) {
	row, err := r.query(req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *GlobalChatMessageRepo) List(ctx context.Context, req *contractrepository.GlobalChatMessageReq) ([]*model.GlobalChatMessage, error) {
	rows, err := r.query(req).Order(gen.Desc(globalchatmessage.FieldID)).All(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatMessage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return result, nil
}

func (r *GlobalChatMessageRepo) Map(ctx context.Context, req *contractrepository.GlobalChatMessageReq) (map[int64]*model.GlobalChatMessage, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.GlobalChatMessage, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *GlobalChatMessageRepo) Page(ctx context.Context, req *contractrepository.GlobalChatMessageReq, pageReq *commonmodel.PageReq) (*contractrepository.GlobalChatMessagePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(globalchatmessage.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.GlobalChatMessage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return &contractrepository.GlobalChatMessagePageResp{Rows: result, Page: &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}}, nil
}

func (r *GlobalChatMessageRepo) Count(ctx context.Context, req *contractrepository.GlobalChatMessageReq) (int, error) {
	return r.query(req).Count(ctx)
}

func (r *GlobalChatMessageRepo) Exist(ctx context.Context, req *contractrepository.GlobalChatMessageReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *GlobalChatMessageRepo) Save(ctx context.Context, item *model.GlobalChatMessage) (*model.GlobalChatMessage, error) {
	row, err := r.db.GlobalChatMessage.Create().SetSenderID(item.SenderID).SetClientMessageID(item.ClientMessageID).SetContent(item.Content).SetMessageType(globalchatmessage.MessageType(item.Type)).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *GlobalChatMessageRepo) query(req *contractrepository.GlobalChatMessageReq) *gen.GlobalChatMessageQuery {
	query := r.db.GlobalChatMessage.Query()
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(globalchatmessage.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(globalchatmessage.IDIn(req.IDs...))
	}
	if req.SenderID != nil {
		query = query.Where(globalchatmessage.SenderIDEQ(*req.SenderID))
	}
	if req.ClientMessageID != nil {
		query = query.Where(globalchatmessage.ClientMessageIDEQ(*req.ClientMessageID))
	}
	if req.BeforeID != nil && *req.BeforeID > 0 {
		query = query.Where(globalchatmessage.IDLT(*req.BeforeID))
	}
	return query
}

func (r *GlobalChatMessageRepo) Revoke(ctx context.Context, id, revokedBy int64) (*model.GlobalChatMessage, error) {
	now := time.Now()
	row, err := r.db.GlobalChatMessage.UpdateOneID(id).SetIsRevoked(true).SetRevokedAt(now).SetRevokedBy(revokedBy).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (*GlobalChatMessageRepo) toModel(row *gen.GlobalChatMessage) *model.GlobalChatMessage {
	return &model.GlobalChatMessage{ID: row.ID, SenderID: row.SenderID, ClientMessageID: row.ClientMessageID, Content: row.Content, Type: enum.MessageType(row.MessageType), Revoked: row.IsRevoked, RevokedAt: row.RevokedAt, RevokedBy: row.RevokedBy, CreatedAt: row.CreatedAt}
}
