package usecase

import (
	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/biz/model"
	"game_idle/internal/enum"
)

type CharacterBackpackUsecase struct {
	characterRepo contractrepository.CharacterRepo
	backpackRepo  contractrepository.CharacterBackpackRepo
	stateUsecase  *CharacterStateUsecase
}

func NewCharacterBackpackUsecase(
	characterRepo contractrepository.CharacterRepo,
	backpackRepo contractrepository.CharacterBackpackRepo,
	stateUsecase *CharacterStateUsecase,
) *CharacterBackpackUsecase {
	return &CharacterBackpackUsecase{
		characterRepo: characterRepo,
		backpackRepo:  backpackRepo,
		stateUsecase:  stateUsecase,
	}
}

type BackpackMapReq struct {
	CharacterID int64
	// ItemIDs 为空时返回全部库存，非空时只返回指定物品。
	ItemIDs []string
}

func (u *CharacterBackpackUsecase) Map(ctx context.Context, req *BackpackMapReq) (map[string]*model.CharacterItem, error) {
	if req.CharacterID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHARACTER_INVALID)
	}
	character, err := u.characterRepo.Get(ctx, &contractrepository.CharacterGetReq{CharacterID: new(req.CharacterID)})
	if err != nil {
		return nil, err
	}
	if character == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHARACTER_NOT_FOUND)
	}
	if character.Status != enum.CharacterStatusActive {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHARACTER_INVALID)
	}
	var items map[string]*model.CharacterItem
	err = u.stateUsecase.Execute(ctx, req.CharacterID, func(runCtx context.Context) error {
		var err error
		items, err = u.backpackRepo.MapItems(runCtx, &contractrepository.BackpackMapReq{
			CharacterID: req.CharacterID,
			ItemIDs:     req.ItemIDs,
		})
		return err
	})
	return items, err
}

func (u *CharacterBackpackUsecase) Persist(ctx context.Context, characterID int64) error {
	return u.stateUsecase.Persist(ctx, characterID)
}
