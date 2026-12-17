package usecase

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/enum"
)

type LarkWebhookDeliveryUsecase struct {
	repo repository.NotificationLarkWebhookDeliveryRepo
}

func NewLarkWebhookDeliveryUsecase(repo repository.NotificationLarkWebhookDeliveryRepo) *LarkWebhookDeliveryUsecase {
	return &LarkWebhookDeliveryUsecase{repo: repo}
}

type PageLarkWebhookDeliveriesReq struct {
	Page             *commonmodel.PageReq
	WebhookID        *string
	EventID          *string
	NotificationType *enum.NotificationType
	Status           *enum.NotificationChannelStatus
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
}

type PageLarkWebhookDeliveriesResp struct {
	Rows []*model.NotificationLarkWebhookDelivery
	Page *commonmodel.PageResp
}

func (u *LarkWebhookDeliveryUsecase) Page(ctx context.Context, req *PageLarkWebhookDeliveriesReq) (*PageLarkWebhookDeliveriesResp, error) {
	if req == nil {
		req = &PageLarkWebhookDeliveriesReq{}
	}
	result, err := u.repo.Page(ctx, &repository.NotificationLarkWebhookDeliveryReq{
		WebhookID: req.WebhookID, EventID: req.EventID,
		NotificationType: req.NotificationType, Status: req.Status,
		CreatedAfter: req.CreatedAfter, CreatedBefore: req.CreatedBefore,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageLarkWebhookDeliveriesResp{Rows: result.Rows, Page: result.Page}, nil
}
