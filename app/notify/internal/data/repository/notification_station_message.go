package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationstationmessage"
	notifyenum "notify/internal/enum"

	utilent "common/pkg/util/ent"
)

var _ contractrepository.NotificationStationMessageRepo = (*NotificationStationMessageRepo)(nil)

type NotificationStationMessageRepo struct {
	db *gen.Client
}

func NewNotificationStationMessageRepo(
	db *gen.Client,
) contractrepository.NotificationStationMessageRepo {
	return &NotificationStationMessageRepo{
		db: db,
	}
}

func (r *NotificationStationMessageRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *NotificationStationMessageRepo) Save(ctx context.Context, message *model.NotificationStationMessage) (*model.NotificationStationMessage, error) {
	if message == nil {
		return nil, fmt.Errorf("notification station message save request is nil")
	}
	save, err := r.getClient(ctx).NotificationStationMessage.Create().
		SetEventID(message.EventID).
		SetNotificationType(notificationstationmessage.NotificationType(message.NotificationType)).
		SetReceiverID(message.ReceiverID).
		SetNillableBusinessKey(message.BusinessKey).
		SetTitle(message.Title).
		SetContent(message.Content).
		SetStatus(notificationstationmessage.Status(notifyenum.NotificationChannelStatusSucceeded)).
		SetNillableReadAt(message.ReadAt).
		Save(ctx)
	if err == nil {
		return r.stationMessage(save), nil
	}
	if !gen.IsConstraintError(err) {
		return nil, err
	}
	query := r.getClient(ctx).NotificationStationMessage.Query().Where(notificationstationmessage.ReceiverIDEQ(message.ReceiverID))
	if message.BusinessKey != nil {
		query = query.Where(notificationstationmessage.BusinessKeyEQ(*message.BusinessKey))
	} else {
		query = query.Where(notificationstationmessage.EventIDEQ(message.EventID))
	}
	_, getErr := query.Only(ctx)
	if getErr != nil {
		return nil, getErr
	}
	return nil, nil
}

func (r *NotificationStationMessageRepo) Get(ctx context.Context, req *contractrepository.NotificationStationMessageReq) (*model.NotificationStationMessage, error) {
	query := r.getClient(ctx).NotificationStationMessage.Query()
	query = r.getQuery(query, req)
	item, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.stationMessage(item), nil
}

func (r *NotificationStationMessageRepo) List(ctx context.Context, req *contractrepository.NotificationStationMessageReq) ([]*model.NotificationStationMessage, error) {
	query := r.getClient(ctx).NotificationStationMessage.Query()
	query = r.getQuery(query, req)
	list, err := query.
		Order(gen.Desc(notificationstationmessage.FieldCreatedAt), gen.Desc(notificationstationmessage.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*model.NotificationStationMessage, 0, len(list))
	for _, item := range list {
		items = append(items, r.stationMessage(item))
	}
	return items, nil
}

func (r *NotificationStationMessageRepo) Map(ctx context.Context, req *contractrepository.NotificationStationMessageReq) (map[int64]*model.
	NotificationStationMessage, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.NotificationStationMessage, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *NotificationStationMessageRepo) Count(ctx context.Context, req *contractrepository.NotificationStationMessageReq) (int, error) {
	query := r.getClient(ctx).NotificationStationMessage.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *NotificationStationMessageRepo) Exist(ctx context.Context, req *contractrepository.NotificationStationMessageReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).NotificationStationMessage.Query(), req).Exist(ctx)
}

func (r *NotificationStationMessageRepo) Page(ctx context.Context, req *contractrepository.NotificationStationMessageReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationStationMessagePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationStationMessage.Query()
	query = r.getQuery(query, req)

	count, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.
		Order(gen.Desc(notificationstationmessage.FieldCreatedAt), gen.Desc(notificationstationmessage.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*model.NotificationStationMessage, 0, len(list))
	for _, item := range list {
		items = append(items, r.stationMessage(item))
	}
	return &contractrepository.NotificationStationMessagePageResp{
		Rows: items,
		Page: &commonmodel.PageResp{
			Total: int64(count),
			Size:  page.Size,
			Page:  page.Page,
		},
	}, nil
}

func (r *NotificationStationMessageRepo) MarkRead(ctx context.Context, req *contractrepository.NotificationStationMessageMarkReadReq) (int, error) {
	if req == nil {
		return 0, fmt.Errorf("notification station message mark read request is nil")
	}
	update := r.getClient(ctx).NotificationStationMessage.Update().
		Where(
			notificationstationmessage.ReceiverIDEQ(req.ReceiverID),
			notificationstationmessage.ReadAtIsNil(),
		)
	if len(req.IDs) > 0 {
		update = update.Where(notificationstationmessage.IDIn(req.IDs...))
	}
	if req.StartTime != nil {
		update = update.Where(notificationstationmessage.CreatedAtGTE(*req.StartTime))
	}
	if req.EndTime != nil {
		update = update.Where(notificationstationmessage.CreatedAtLTE(*req.EndTime))
	}
	count, err := update.SetReadAt(time.Now()).Save(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *NotificationStationMessageRepo) CountUnread(ctx context.Context, receiverID int64) (int, error) {

	count, err := r.getClient(ctx).NotificationStationMessage.Query().
		Where(
			notificationstationmessage.ReceiverIDEQ(receiverID),
			notificationstationmessage.ReadAtIsNil(),
		).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *NotificationStationMessageRepo) getQuery(query *gen.NotificationStationMessageQuery, req *contractrepository.NotificationStationMessageReq) *gen.NotificationStationMessageQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationstationmessage.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(notificationstationmessage.IDIn(req.IDs...))
	}
	if len(req.EventIDs) > 0 {
		query = query.Where(notificationstationmessage.EventIDIn(req.EventIDs...))
	}
	if req.EventID != nil {
		query = query.Where(notificationstationmessage.EventIDEQ(*req.EventID))
	}
	if req.BatchID != nil {
		query = query.Where(notificationstationmessage.EventIDHasPrefix(fmt.Sprintf("station_announcement:%d:", *req.BatchID)))
	}
	if req.ReceiverID != nil {
		query = query.Where(notificationstationmessage.ReceiverIDEQ(*req.ReceiverID))
	}
	if req.NotificationType != nil {
		query = query.Where(notificationstationmessage.NotificationTypeEQ(notificationstationmessage.NotificationType(*req.NotificationType)))
	}
	if req.Status != nil {
		query = query.Where(notificationstationmessage.StatusEQ(notificationstationmessage.Status(*req.Status)))
	}
	if req.CreatedAfter != nil {
		query = query.Where(notificationstationmessage.CreatedAtGTE(*req.CreatedAfter))
	}
	if req.CreatedBefore != nil {
		query = query.Where(notificationstationmessage.CreatedAtLTE(*req.CreatedBefore))
	}
	if req.Unread != nil {
		if *req.Unread {
			query = query.Where(notificationstationmessage.ReadAtIsNil())
		} else {
			query = query.Where(notificationstationmessage.ReadAtNotNil())
		}
	}
	return query
}

func (r *NotificationStationMessageRepo) stationMessage(item *gen.NotificationStationMessage) *model.NotificationStationMessage {
	if item == nil {
		return nil
	}
	batchID := int64(0)
	if batch, ok := strings.CutPrefix(item.EventID, "station_announcement:"); ok {
		if id, _, found := strings.Cut(batch, ":"); found {
			batchID, _ = strconv.ParseInt(id, 10, 64)
		}
	}
	return &model.NotificationStationMessage{
		ID:               item.ID,
		EventID:          item.EventID,
		BatchID:          batchID,
		NotificationType: notifyenum.NotificationType(item.NotificationType),
		ReceiverID:       item.ReceiverID,
		BusinessKey:      item.BusinessKey,
		Title:            item.Title,
		Content:          item.Content,
		Status:           notifyenum.NotificationChannelStatus(item.Status),
		ReadAt:           item.ReadAt,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}
