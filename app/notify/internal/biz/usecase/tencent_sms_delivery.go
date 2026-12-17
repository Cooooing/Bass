package usecase

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/enum"
)

type TencentSMSDeliveryUsecase struct {
	repo repository.NotificationTencentSMSDeliveryRepo
}

func NewTencentSMSDeliveryUsecase(repo repository.NotificationTencentSMSDeliveryRepo) *TencentSMSDeliveryUsecase {
	return &TencentSMSDeliveryUsecase{repo: repo}
}

type PageTencentSMSDeliveriesReq struct {
	Page             *commonmodel.PageReq
	ReceiverID       *int64
	Phone            *string
	EventID          *string
	NotificationType *enum.NotificationType
	Status           *enum.NotificationChannelStatus
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
}

type PageTencentSMSDeliveriesResp struct {
	Rows []*model.NotificationTencentSMSDelivery
	Page *commonmodel.PageResp
}

func (u *TencentSMSDeliveryUsecase) Page(ctx context.Context, req *PageTencentSMSDeliveriesReq) (*PageTencentSMSDeliveriesResp, error) {
	if req == nil {
		req = &PageTencentSMSDeliveriesReq{}
	}
	result, err := u.repo.Page(ctx, &repository.NotificationTencentSMSDeliveryReq{
		ReceiverID: req.ReceiverID, Phone: req.Phone, EventID: req.EventID,
		NotificationType: req.NotificationType, Status: req.Status,
		CreatedAfter: req.CreatedAfter, CreatedBefore: req.CreatedBefore,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageTencentSMSDeliveriesResp{Rows: result.Rows, Page: result.Page}, nil
}
