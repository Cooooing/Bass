package usecase

import (
	"context"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

type BackpackUsecase struct {
	backpackRepo contractrpc.BackpackRepo
}

func NewBackpackUsecase(
	backpackRepo contractrpc.BackpackRepo,
) *BackpackUsecase {
	return &BackpackUsecase{
		backpackRepo: backpackRepo,
	}
}

type BackpackMapReq struct {
	CharacterID int64
	ItemIDs     []string
}

func (u *BackpackUsecase) Map(ctx context.Context, req *BackpackMapReq) (map[string]*model.CharacterItem, error) {
	return u.backpackRepo.Map(ctx, &contractrpc.BackpackMapReq{
		CharacterID: req.CharacterID,
		ItemIDs:     req.ItemIDs,
	})
}
