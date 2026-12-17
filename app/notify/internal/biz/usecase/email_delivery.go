package usecase

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/enum"
)

type EmailDeliveryUsecase struct {
	repo repository.NotificationEmailDeliveryRepo
}

func NewEmailDeliveryUsecase(repo repository.NotificationEmailDeliveryRepo) *EmailDeliveryUsecase {
	return &EmailDeliveryUsecase{repo: repo}
}

type PageEmailDeliveriesReq struct {
	Page             *commonmodel.PageReq
	ReceiverID       *int64
	EventID          *string
	BatchID          *int64
	NotificationType *enum.NotificationType
	Status           *enum.NotificationChannelStatus
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
}

type PageEmailDeliveriesResp struct {
	Rows []*model.NotificationEmailDelivery
	Page *commonmodel.PageResp
}

func (u *EmailDeliveryUsecase) Page(ctx context.Context, req *PageEmailDeliveriesReq) (*PageEmailDeliveriesResp, error) {
	if req == nil {
		req = &PageEmailDeliveriesReq{}
	}
	result, err := u.repo.Page(ctx, &repository.NotificationEmailDeliveryReq{
		ReceiverID: req.ReceiverID, EventID: req.EventID, BatchID: req.BatchID,
		NotificationType: req.NotificationType, Status: req.Status,
		CreatedAfter: req.CreatedAfter, CreatedBefore: req.CreatedBefore,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageEmailDeliveriesResp{Rows: result.Rows, Page: result.Page}, nil
}
