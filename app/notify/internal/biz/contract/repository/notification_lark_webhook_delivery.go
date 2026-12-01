package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationLarkWebhookDeliveryRepo interface {
	SaveOrGet(ctx context.Context, delivery *model.NotificationLarkWebhookDelivery) (*model.NotificationLarkWebhookDelivery, error)
	Get(ctx context.Context, req *NotificationLarkWebhookDeliveryReq) (*model.NotificationLarkWebhookDelivery, error)
	List(ctx context.Context, req *NotificationLarkWebhookDeliveryReq) ([]*model.NotificationLarkWebhookDelivery, error)
	Map(ctx context.Context, req *NotificationLarkWebhookDeliveryReq) (map[int64]*model.NotificationLarkWebhookDelivery, error)
	Count(ctx context.Context, req *NotificationLarkWebhookDeliveryReq) (int, error)
	Page(ctx context.Context, req *NotificationLarkWebhookDeliveryReq, page *commonmodel.PageReq) (*NotificationLarkWebhookDeliveryPageResp, error)
	Exist(ctx context.Context, req *NotificationLarkWebhookDeliveryReq) (bool, error)
	Claim(ctx context.Context, req *NotificationLarkWebhookDeliveryClaimReq) (bool, error)
	UpdateStatus(ctx context.Context, req *NotificationLarkWebhookDeliveryUpdateStatusReq) error
}

type NotificationLarkWebhookDeliveryPageResp struct {
	Rows []*model.NotificationLarkWebhookDelivery
	Page *commonmodel.PageResp
}

type NotificationLarkWebhookDeliveryClaimReq struct {
	ID                int64
	Now               time.Time
	ProcessingTimeout time.Duration
	RetryUnknown      bool
}

type NotificationLarkWebhookDeliveryUpdateStatusReq struct {
	ID         int64
	Status     notifyenum.NotificationChannelStatus
	HTTPStatus *int
	RespBody   *string
	SentAt     *time.Time
}

type NotificationLarkWebhookDeliveryReq struct {
	Page             *commonmodel.PageReq
	ID               *int64
	IDs              []int64
	EventID          *string
	EventIDs         []string
	NotificationType *notifyenum.NotificationType
	WebhookID        *string
	Status           *notifyenum.NotificationChannelStatus
}
