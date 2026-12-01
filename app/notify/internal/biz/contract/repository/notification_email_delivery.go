package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationEmailDeliveryRepo interface {
	SaveOrGet(ctx context.Context, delivery *model.NotificationEmailDelivery) (*model.NotificationEmailDelivery, error)
	Get(ctx context.Context, req *NotificationEmailDeliveryReq) (*model.NotificationEmailDelivery, error)
	List(ctx context.Context, req *NotificationEmailDeliveryReq) ([]*model.NotificationEmailDelivery, error)
	Map(ctx context.Context, req *NotificationEmailDeliveryReq) (map[int64]*model.NotificationEmailDelivery, error)
	Count(ctx context.Context, req *NotificationEmailDeliveryReq) (int, error)
	Page(ctx context.Context, req *NotificationEmailDeliveryReq, page *commonmodel.PageReq) (*NotificationEmailDeliveryPageResp, error)
	Exist(ctx context.Context, req *NotificationEmailDeliveryReq) (bool, error)
	Claim(ctx context.Context, req *NotificationEmailDeliveryClaimReq) (bool, error)
	UpdateStatus(ctx context.Context, req *NotificationEmailDeliveryUpdateStatusReq) error
}

type NotificationEmailDeliveryPageResp struct {
	Rows []*model.NotificationEmailDelivery
	Page *commonmodel.PageResp
}

type NotificationEmailDeliveryClaimReq struct {
	ID                int64
	Now               time.Time
	ProcessingTimeout time.Duration
	RetryUnknown      bool
}

type NotificationEmailDeliveryUpdateStatusReq struct {
	ID                int64
	Status            notifyenum.NotificationChannelStatus
	ProviderMessageID *string
	ProviderResp      *string
	SentAt            *time.Time
}

type NotificationEmailDeliveryReq struct {
	Page             *commonmodel.PageReq
	ID               *int64
	IDs              []int64
	EventID          *string
	EventIDs         []string
	NotificationType *notifyenum.NotificationType
	ReceiverID       *int64
	ToEmail          *string
	Status           *notifyenum.NotificationChannelStatus
}
