package usecase

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/enum"
)

type StationDeliveryUsecase struct {
	repo repository.NotificationStationMessageRepo
}

func NewStationDeliveryUsecase(repo repository.NotificationStationMessageRepo) *StationDeliveryUsecase {
	return &StationDeliveryUsecase{repo: repo}
}

type PageStationDeliveriesReq struct {
	Page             *commonmodel.PageReq
	ReceiverID       *int64
	EventID          *string
	BatchID          *int64
	NotificationType *enum.NotificationType
	Status           *enum.NotificationChannelStatus
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
}

type PageStationDeliveriesResp struct {
	Rows []*model.NotificationStationMessage
	Page *commonmodel.PageResp
}

func (u *StationDeliveryUsecase) Page(ctx context.Context, req *PageStationDeliveriesReq) (*PageStationDeliveriesResp, error) {
	if req == nil {
		req = &PageStationDeliveriesReq{}
	}
	result, err := u.repo.Page(ctx, &repository.NotificationStationMessageReq{
		ReceiverID: req.ReceiverID, EventID: req.EventID, BatchID: req.BatchID,
		NotificationType: req.NotificationType, Status: req.Status,
		CreatedAfter: req.CreatedAfter, CreatedBefore: req.CreatedBefore,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageStationDeliveriesResp{Rows: result.Rows, Page: result.Page}, nil
}
