package usecase

import (
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
)

type HolidayUsecase struct {
	holidayRepo contractrpc.HolidayClient
}

func NewHolidayUsecase(holidayRepo contractrpc.HolidayClient) *HolidayUsecase {
	return &HolidayUsecase{holidayRepo: holidayRepo}
}

func (u *HolidayUsecase) GetCurrent(ctx context.Context) (*model.HolidayInfo, error) {
	return u.holidayRepo.GetCurrent(ctx)
}
