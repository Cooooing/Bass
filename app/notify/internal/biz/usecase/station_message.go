package usecase

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type StationMessageUsecase struct {
	stationMessageRepo contractrepository.NotificationStationMessageRepo
}

func NewStationMessageUsecase(
	stationMessageRepo contractrepository.NotificationStationMessageRepo,
) *StationMessageUsecase {
	return &StationMessageUsecase{
		stationMessageRepo: stationMessageRepo,
	}
}

type StationMessagePageReq struct {
	Page             *commonmodel.PageReq
	IDs              []int64
	ReceiverID       *int64
	NotificationType *notifyenum.NotificationType
	Unread           *bool
}

type StationMessagePageResp struct {
	Rows []*model.NotificationStationMessage
	Page *commonmodel.PageResp
}

func (u *StationMessageUsecase) Page(ctx context.Context, req *StationMessagePageReq) (*StationMessagePageResp, error) {
	if req == nil {
		req = &StationMessagePageReq{}
	}
	pageResp, err := u.stationMessageRepo.Page(ctx, &contractrepository.NotificationStationMessageQuery{
		Page:             req.Page,
		IDs:              req.IDs,
		ReceiverID:       req.ReceiverID,
		NotificationType: req.NotificationType,
		Unread:           req.Unread,
	})
	if err != nil {
		return nil, err
	}
	return &StationMessagePageResp{
		Rows: pageResp.Rows,
		Page: pageResp.Page,
	}, nil
}

type StationMessageMarkReadReq struct {
	ReceiverID int64
	IDs        []int64
	StartTime  *time.Time
	EndTime    *time.Time
}

func (u *StationMessageUsecase) MarkRead(ctx context.Context, req *StationMessageMarkReadReq) (int, error) {
	if req == nil {
		req = &StationMessageMarkReadReq{}
	}
	count, err := u.stationMessageRepo.MarkRead(ctx, &contractrepository.NotificationStationMessageMarkReadReq{
		ReceiverID: req.ReceiverID,
		IDs:        req.IDs,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (u *StationMessageUsecase) CountUnread(ctx context.Context, receiverID int64) (int, error) {

	count, err := u.stationMessageRepo.CountUnread(ctx, receiverID)
	if err != nil {
		return 0, err
	}
	return count, nil
}
