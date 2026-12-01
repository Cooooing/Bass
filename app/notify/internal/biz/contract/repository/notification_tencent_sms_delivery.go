package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationTencentSMSDeliveryRepo interface {
	SaveOrGet(ctx context.Context, delivery *model.NotificationTencentSMSDelivery) (*model.NotificationTencentSMSDelivery, error)
	Get(ctx context.Context, req *NotificationTencentSMSDeliveryReq) (*model.NotificationTencentSMSDelivery, error)
	List(ctx context.Context, req *NotificationTencentSMSDeliveryReq) ([]*model.NotificationTencentSMSDelivery, error)
	Map(ctx context.Context, req *NotificationTencentSMSDeliveryReq) (map[int64]*model.NotificationTencentSMSDelivery, error)
	Count(ctx context.Context, req *NotificationTencentSMSDeliveryReq) (int, error)
	Page(ctx context.Context, req *NotificationTencentSMSDeliveryReq, page *commonmodel.PageReq) (*NotificationTencentSMSDeliveryPageResp, error)
	Exist(ctx context.Context, req *NotificationTencentSMSDeliveryReq) (bool, error)
	Claim(ctx context.Context, req *NotificationTencentSMSDeliveryClaimReq) (bool, error)
	UpdateStatus(ctx context.Context, req *NotificationTencentSMSDeliveryUpdateStatusReq) error
}

type NotificationTencentSMSDeliveryPageResp struct {
	Rows []*model.NotificationTencentSMSDelivery
	Page *commonmodel.PageResp
}

type NotificationTencentSMSDeliveryClaimReq struct {
	ID                int64
	Now               time.Time
	ProcessingTimeout time.Duration
	RetryUnknown      bool
}

type NotificationTencentSMSDeliveryUpdateStatusReq struct {
	ID                int64
	Status            notifyenum.NotificationChannelStatus
	ProviderRequestID *string
	ProviderCode      *string
	ProviderMessage   *string
	SentAt            *time.Time
}

type NotificationTencentSMSDeliveryReq struct {
	Page             *commonmodel.PageReq
	ID               *int64
	IDs              []int64
	EventID          *string
	EventIDs         []string
	NotificationType *notifyenum.NotificationType
	ReceiverID       *int64
	Phone            *string
	Status           *notifyenum.NotificationChannelStatus
}
