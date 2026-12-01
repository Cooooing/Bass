package usecase

import (
	"context"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

type CharacterAbilityUsecase struct {
	characterAbilityRepo contractrpc.CharacterAbilityRepo
}

func NewCharacterAbilityUsecase(
	characterAbilityRepo contractrpc.CharacterAbilityRepo,
) *CharacterAbilityUsecase {
	return &CharacterAbilityUsecase{
		characterAbilityRepo: characterAbilityRepo,
	}
}

func (u *CharacterAbilityUsecase) Map(
	ctx context.Context,
	characterID int64,
) (map[string]*model.CharacterAbility, error) {
	return u.characterAbilityRepo.Map(ctx, characterID)
}
