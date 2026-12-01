package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"time"

	contractrepository "im/internal/biz/contract/repository"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/privatechatsession"
)

type PrivateChatSessionRepo struct{ db *gen.Client }

func NewPrivateChatSessionRepo(db *gen.Client) contractrepository.PrivateChatSessionRepo {
	return &PrivateChatSessionRepo{db: db}
}

func (r *PrivateChatSessionRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *PrivateChatSessionRepo) Get(ctx context.Context, req *contractrepository.PrivateChatSessionReq) (*model.PrivateChatSession, error) {
	row, err := r.query(r.client(ctx).PrivateChatSession.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *PrivateChatSessionRepo) List(ctx context.Context, req *contractrepository.PrivateChatSessionReq) ([]*model.PrivateChatSession, error) {
	rows, err := r.query(r.client(ctx).PrivateChatSession.Query(), req).Order(gen.Desc(privatechatsession.FieldIsPinned), gen.Desc(privatechatsession.FieldLastMessageAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.PrivateChatSession, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return result, nil
}

func (r *PrivateChatSessionRepo) Map(ctx context.Context, req *contractrepository.PrivateChatSessionReq) (map[int64]*model.PrivateChatSession, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.PrivateChatSession, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *PrivateChatSessionRepo) Page(ctx context.Context, req *contractrepository.PrivateChatSessionReq, pageReq *commonmodel.PageReq) (*contractrepository.PrivateChatSessionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.client(ctx).PrivateChatSession.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(privatechatsession.FieldIsPinned), gen.Desc(privatechatsession.FieldLastMessageAt)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.PrivateChatSession, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.toModel(row))
	}
	return &contractrepository.PrivateChatSessionPageResp{Rows: result, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *PrivateChatSessionRepo) Count(ctx context.Context, req *contractrepository.PrivateChatSessionReq) (int, error) {
	return r.query(r.client(ctx).PrivateChatSession.Query(), req).Count(ctx)
}

func (r *PrivateChatSessionRepo) Exist(ctx context.Context, req *contractrepository.PrivateChatSessionReq) (bool, error) {
	return r.query(r.client(ctx).PrivateChatSession.Query(), req).Exist(ctx)
}

func (r *PrivateChatSessionRepo) query(query *gen.PrivateChatSessionQuery, req *contractrepository.PrivateChatSessionReq) *gen.PrivateChatSessionQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(privatechatsession.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(privatechatsession.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(privatechatsession.UserIDEQ(*req.UserID))
	}
	if req.CounterpartID != nil {
		query = query.Where(privatechatsession.PeerUserIDEQ(*req.CounterpartID))
	}
	return query
}

func (r *PrivateChatSessionRepo) CountUnread(ctx context.Context, userID int64) (uint32, error) {
	rows, err := r.client(ctx).PrivateChatSession.Query().Where(privatechatsession.UserIDEQ(userID)).Select(privatechatsession.FieldUnreadCount).All(ctx)
	if err != nil {
		return 0, err
	}
	var total uint32
	for _, row := range rows {
		total += row.UnreadCount
	}
	return total, nil
}

func (r *PrivateChatSessionRepo) Save(ctx context.Context, item *model.PrivateChatSession) (*model.PrivateChatSession, error) {
	row, err := r.client(ctx).PrivateChatSession.Create().SetUserID(item.UserID).SetPeerUserID(item.PeerUserID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *PrivateChatSessionRepo) UpdateAfterSend(ctx context.Context, req *contractrepository.PrivateChatSessionUpdateAfterSendReq) error {
	update := r.client(ctx).PrivateChatSession.Update().Where(privatechatsession.UserIDEQ(req.UserID), privatechatsession.PeerUserIDEQ(req.CounterpartID)).SetLastMessageID(req.MessageID).SetLastMessageAt(time.Now())
	if req.IncrementUnread {
		update.AddUnreadCount(1)
	}
	return update.Exec(ctx)
}

func (r *PrivateChatSessionRepo) MarkRead(ctx context.Context, userID, peerUserID, messageID int64) error {
	return r.client(ctx).PrivateChatSession.Update().Where(privatechatsession.UserIDEQ(userID), privatechatsession.PeerUserIDEQ(peerUserID)).SetLastReadMessageID(messageID).SetUnreadCount(0).Exec(ctx)
}

func (r *PrivateChatSessionRepo) SetMuted(ctx context.Context, userID, peerUserID int64, muted bool) error {
	return r.client(ctx).PrivateChatSession.Update().Where(privatechatsession.UserIDEQ(userID), privatechatsession.PeerUserIDEQ(peerUserID)).SetIsMuted(muted).Exec(ctx)
}

func (r *PrivateChatSessionRepo) SetPinned(ctx context.Context, userID, peerUserID int64, pinned bool) error {
	return r.client(ctx).PrivateChatSession.Update().Where(privatechatsession.UserIDEQ(userID), privatechatsession.PeerUserIDEQ(peerUserID)).SetIsPinned(pinned).Exec(ctx)
}

func (*PrivateChatSessionRepo) toModel(row *gen.PrivateChatSession) *model.PrivateChatSession {
	return &model.PrivateChatSession{ID: row.ID, UserID: row.UserID, PeerUserID: row.PeerUserID, LastMessageID: row.LastMessageID, LastMessageAt: row.LastMessageAt, LastReadMessageID: row.LastReadMessageID, UnreadCount: row.UnreadCount, Muted: row.IsMuted, Pinned: row.IsPinned}
}
