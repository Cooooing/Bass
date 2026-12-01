package usecase

import (
	"context"

	contractrepository "user/internal/biz/contract/repository"

	"user/internal/biz/model"
)

type LocationUsecase struct {
	locationRepo contractrepository.LocationRepo
}

func NewLocationUsecase(
	locationRepo contractrepository.LocationRepo,
) *LocationUsecase {
	return &LocationUsecase{
		locationRepo: locationRepo,
	}
}

func (s *LocationUsecase) GetByUserID(ctx context.Context, userID int64) (*model.Location, error) {
	return s.locationRepo.Get(ctx, &contractrepository.LocationGetReq{
		UserID: new(userID),
	})
}
