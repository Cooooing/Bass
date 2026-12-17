package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"fmt"
	"strconv"
	"strings"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationemaildelivery"
	notifyenum "notify/internal/enum"

	utilent "common/pkg/util/ent"
)

var _ contractrepository.NotificationEmailDeliveryRepo = (*NotificationEmailDeliveryRepo)(nil)

type NotificationEmailDeliveryRepo struct {
	db *gen.Client
}

func NewNotificationEmailDeliveryRepo(
	db *gen.Client,
) contractrepository.NotificationEmailDeliveryRepo {
	return &NotificationEmailDeliveryRepo{
		db: db,
	}
}

func (r *NotificationEmailDeliveryRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *NotificationEmailDeliveryRepo) SaveOrGet(ctx context.Context, delivery *model.NotificationEmailDelivery) (*model.NotificationEmailDelivery, error) {
	save, err := r.getClient(ctx).NotificationEmailDelivery.Create().
		SetEventID(delivery.EventID).
		SetNotificationType(notificationemaildelivery.NotificationType(delivery.NotificationType)).
		SetNillableReceiverID(delivery.ReceiverID).
		SetToEmail(delivery.ToEmail).
		SetSubject(delivery.Subject).
		SetBody(delivery.Body).
		SetContentType(delivery.ContentType).
		SetStatus(notificationemaildelivery.Status(delivery.Status)).
		SetNillableProviderMessageID(delivery.ProviderMessageID).
		SetNillableProviderResp(delivery.ProviderResp).
		SetNillableSentAt(delivery.SentAt).
		Save(ctx)
	if err == nil {
		return r.emailDelivery(save), nil
	}
	if !gen.IsConstraintError(err) {
		return nil, err
	}
	exist, getErr := r.getClient(ctx).NotificationEmailDelivery.Query().
		Where(
			notificationemaildelivery.EventIDEQ(delivery.EventID),
			notificationemaildelivery.ToEmailEQ(delivery.ToEmail),
		).
		Only(ctx)
	if getErr != nil {
		return nil, getErr
	}
	return r.emailDelivery(exist), nil
}

func (r *NotificationEmailDeliveryRepo) Get(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq) (*model.NotificationEmailDelivery, error) {
	list, err := r.List(ctx, req)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return list[0], nil
}

func (r *NotificationEmailDeliveryRepo) List(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq) ([]*model.NotificationEmailDelivery, error) {
	query := r.getClient(ctx).NotificationEmailDelivery.Query()
	query = r.getEmailQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.NotificationEmailDelivery, 0, len(list))
	for _, item := range list {
		result = append(result, r.emailDelivery(item))
	}
	return result, nil
}

func (r *NotificationEmailDeliveryRepo) Map(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq) (map[int64]*model.
	NotificationEmailDelivery, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.NotificationEmailDelivery, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *NotificationEmailDeliveryRepo) Count(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq) (int, error) {
	query := r.getClient(ctx).NotificationEmailDelivery.Query()
	query = r.getEmailQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *NotificationEmailDeliveryRepo) Exist(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq) (bool, error) {
	return r.getEmailQuery(r.getClient(ctx).NotificationEmailDelivery.Query(), req).Exist(ctx)
}

func (r *NotificationEmailDeliveryRepo) Page(ctx context.Context, req *contractrepository.NotificationEmailDeliveryReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationEmailDeliveryPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationEmailDelivery.Query()
	query = r.getEmailQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.
		Order(gen.Desc(notificationemaildelivery.FieldCreatedAt), gen.Desc(notificationemaildelivery.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.NotificationEmailDelivery, 0, len(list))
	for _, item := range list {
		result = append(result, r.emailDelivery(item))
	}
	return &contractrepository.NotificationEmailDeliveryPageResp{
		Rows: result,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *NotificationEmailDeliveryRepo) UpdateStatus(ctx context.Context, req *contractrepository.NotificationEmailDeliveryUpdateStatusReq) error {
	update := r.getClient(ctx).NotificationEmailDelivery.Update().
		Where(notificationemaildelivery.IDEQ(req.ID), notificationemaildelivery.StatusNEQ(notificationemaildelivery.Status(notifyenum.NotificationChannelStatusSucceeded))).
		SetStatus(notificationemaildelivery.Status(req.Status)).
		SetNillableProviderMessageID(req.ProviderMessageID).
		SetNillableProviderResp(req.ProviderResp)
	if req.SentAt != nil {
		update.SetSentAt(*req.SentAt)
	}
	return update.Exec(ctx)
}

func (r *NotificationEmailDeliveryRepo) getEmailQuery(query *gen.NotificationEmailDeliveryQuery, req *contractrepository.NotificationEmailDeliveryReq) *gen.NotificationEmailDeliveryQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationemaildelivery.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(notificationemaildelivery.IDIn(req.IDs...))
	}
	if req.EventID != nil {
		query = query.Where(notificationemaildelivery.EventIDEQ(*req.EventID))
	}
	if len(req.EventIDs) > 0 {
		query = query.Where(notificationemaildelivery.EventIDIn(req.EventIDs...))
	}
	if req.NotificationType != nil {
		query = query.Where(notificationemaildelivery.NotificationTypeEQ(notificationemaildelivery.NotificationType(*req.NotificationType)))
	}
	if req.ReceiverID != nil {
		query = query.Where(notificationemaildelivery.ReceiverIDEQ(*req.ReceiverID))
	}
	if req.ToEmail != nil {
		query = query.Where(notificationemaildelivery.ToEmailEQ(*req.ToEmail))
	}
	if req.Status != nil {
		query = query.Where(notificationemaildelivery.StatusEQ(notificationemaildelivery.Status(*req.Status)))
	}
	if req.BatchID != nil {
		query = query.Where(notificationemaildelivery.EventIDHasPrefix(fmt.Sprintf("email_announcement:%d:", *req.BatchID)))
	}
	if req.CreatedAfter != nil {
		query = query.Where(notificationemaildelivery.CreatedAtGTE(*req.CreatedAfter))
	}
	if req.CreatedBefore != nil {
		query = query.Where(notificationemaildelivery.CreatedAtLTE(*req.CreatedBefore))
	}
	return query
}

func (r *NotificationEmailDeliveryRepo) emailDelivery(item *gen.NotificationEmailDelivery) *model.NotificationEmailDelivery {
	if item == nil {
		return nil
	}
	batchID := int64(0)
	if batch, ok := strings.CutPrefix(item.EventID, "email_announcement:"); ok {
		if id, _, found := strings.Cut(batch, ":"); found {
			batchID, _ = strconv.ParseInt(id, 10, 64)
		}
	}
	return &model.NotificationEmailDelivery{
		ID:                item.ID,
		EventID:           item.EventID,
		BatchID:           batchID,
		NotificationType:  notifyenum.NotificationType(item.NotificationType),
		ReceiverID:        item.ReceiverID,
		ToEmail:           item.ToEmail,
		Subject:           item.Subject,
		Body:              item.Body,
		ContentType:       item.ContentType,
		Status:            notifyenum.NotificationChannelStatus(item.Status),
		ProviderMessageID: item.ProviderMessageID,
		ProviderResp:      item.ProviderResp,
		SentAt:            item.SentAt,
		CreatedAt:         item.CreatedAt,
		UpdatedAt:         item.UpdatedAt,
	}
}
