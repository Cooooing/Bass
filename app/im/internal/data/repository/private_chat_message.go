package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"time"

	contractrepository "im/internal/biz/contract/repository"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/privatechatmessage"
	"im/internal/enum"
)

type PrivateChatMessageRepo struct{ db *gen.Client }

func NewPrivateChatMessageRepo(db *gen.Client) contractrepository.PrivateChatMessageRepo {
	return &PrivateChatMessageRepo{db: db}
}
func (r *PrivateChatMessageRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *PrivateChatMessageRepo) Get(ctx context.Context, req *contractrepository.PrivateChatMessageReq) (*model.PrivateChatMessage, error) {
	row, err := r.query(r.client(ctx).PrivateChatMessage.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *PrivateChatMessageRepo) List(ctx context.Context, req *contractrepository.PrivateChatMessageReq) ([]*model.PrivateChatMessage, error) {
	rows, err := r.query(r.client(ctx).PrivateChatMessage.Query(), req).Order(gen.Desc(privatechatmessage.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.PrivateChatMessage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return result, nil
}

func (r *PrivateChatMessageRepo) Map(ctx context.Context, req *contractrepository.PrivateChatMessageReq) (map[int64]*model.PrivateChatMessage, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.PrivateChatMessage, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *PrivateChatMessageRepo) Page(ctx context.Context, req *contractrepository.PrivateChatMessageReq, pageReq *commonmodel.PageReq) (*contractrepository.PrivateChatMessagePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.client(ctx).PrivateChatMessage.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(privatechatmessage.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.PrivateChatMessage, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return &contractrepository.PrivateChatMessagePageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *PrivateChatMessageRepo) Count(ctx context.Context, req *contractrepository.PrivateChatMessageReq) (int, error) {
	return r.query(r.client(ctx).PrivateChatMessage.Query(), req).Count(ctx)
}

func (r *PrivateChatMessageRepo) Exist(ctx context.Context, req *contractrepository.PrivateChatMessageReq) (bool, error) {
	return r.query(r.client(ctx).PrivateChatMessage.Query(), req).Exist(ctx)
}

func (r *PrivateChatMessageRepo) Save(ctx context.Context, item *model.PrivateChatMessage) (*model.PrivateChatMessage, error) {
	row, err := r.client(ctx).PrivateChatMessage.Create().SetSenderID(item.SenderID).SetReceiverID(item.ReceiverID).SetClientMessageID(item.ClientMessageID).SetContent(item.Content).SetMessageType(privatechatmessage.MessageType(item.Type)).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *PrivateChatMessageRepo) query(query *gen.PrivateChatMessageQuery, req *contractrepository.PrivateChatMessageReq) *gen.PrivateChatMessageQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(privatechatmessage.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(privatechatmessage.IDIn(req.IDs...))
	}
	if req.SenderID != nil {
		query = query.Where(privatechatmessage.SenderIDEQ(*req.SenderID))
	}
	if req.ReceiverID != nil {
		query = query.Where(privatechatmessage.ReceiverIDEQ(*req.ReceiverID))
	}
	if req.ClientMessageID != nil {
		query = query.Where(privatechatmessage.ClientMessageIDEQ(*req.ClientMessageID))
	}
	if req.UserID != nil && req.CounterpartID != nil {
		query = query.Where(privatechatmessage.Or(
			privatechatmessage.And(privatechatmessage.SenderIDEQ(*req.UserID), privatechatmessage.ReceiverIDEQ(*req.CounterpartID)),
			privatechatmessage.And(privatechatmessage.SenderIDEQ(*req.CounterpartID), privatechatmessage.ReceiverIDEQ(*req.UserID)),
		))
	}
	if req.BeforeID != nil && *req.BeforeID > 0 {
		query = query.Where(privatechatmessage.IDLT(*req.BeforeID))
	}
	return query
}

func (r *PrivateChatMessageRepo) Revoke(ctx context.Context, id, revokedBy int64) (*model.PrivateChatMessage, error) {
	now := time.Now()
	row, err := r.client(ctx).PrivateChatMessage.UpdateOneID(id).SetIsRevoked(true).SetRevokedAt(now).SetRevokedBy(revokedBy).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (*PrivateChatMessageRepo) toModel(row *gen.PrivateChatMessage) *model.PrivateChatMessage {
	return &model.PrivateChatMessage{ID: row.ID, SenderID: row.SenderID, ReceiverID: row.ReceiverID, ClientMessageID: row.ClientMessageID, Content: row.Content, Type: enum.MessageType(row.MessageType), Revoked: row.IsRevoked, RevokedAt: row.RevokedAt, RevokedBy: row.RevokedBy, CreatedAt: row.CreatedAt}
}
