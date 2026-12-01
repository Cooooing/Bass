package usecase

import (
	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/biz/model"
	"game_idle/internal/enum"
)

type CharacterAbilityUsecase struct {
	characterAbilityRepo contractrepository.CharacterAbilityRepo
	stateUsecase         *CharacterStateUsecase
}

func NewCharacterAbilityUsecase(
	characterAbilityRepo contractrepository.CharacterAbilityRepo,
	stateUsecase *CharacterStateUsecase,
) *CharacterAbilityUsecase {
	return &CharacterAbilityUsecase{
		characterAbilityRepo: characterAbilityRepo,
		stateUsecase:         stateUsecase,
	}
}

func (u *CharacterAbilityUsecase) Map(
	ctx context.Context,
	characterID int64,
) (map[enum.Ability]*model.CharacterAbility, error) {
	var rows map[enum.Ability]*model.CharacterAbility
	err := u.stateUsecase.Execute(ctx, characterID, func(runCtx context.Context) error {
		var err error
		rows, err = u.characterAbilityRepo.Map(runCtx, &contractrepository.CharacterAbilityMapReq{
			CharacterID: characterID,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row.NextLevelExp = int64(row.Level) * int64(row.Level) * 100
	}
	for _, abilityID := range enum.AbilityMap.EnumValues() {
		ability := enum.Ability(abilityID)
		if rows[ability] == nil {
			rows[ability] = &model.CharacterAbility{
				CharacterID:  characterID,
				AbilityID:    ability,
				Level:        1,
				Exp:          0,
				NextLevelExp: 100,
			}
		}
	}
	return rows, nil
}

func (u *CharacterAbilityUsecase) Persist(ctx context.Context, characterID int64) error {
	return u.stateUsecase.Persist(ctx, characterID)
}

func (u *CharacterAbilityUsecase) CheckLevel(
	ctx context.Context,
	characterID int64,
	abilityID enum.Ability,
	requiredLevel int32,
) error {
	if abilityID == "" || requiredLevel <= 0 {
		return nil
	}
	abilities, err := u.characterAbilityRepo.Map(ctx, &contractrepository.CharacterAbilityMapReq{
		CharacterID: characterID,
		AbilityIDs:  []enum.Ability{abilityID},
	})
	if err != nil {
		return err
	}
	ability := abilities[abilityID]
	if ability == nil {
		if requiredLevel <= 1 {
			return nil
		}
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_ABILITY_LEVEL_INSUFFICIENT)
	}
	if ability.Level < requiredLevel {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_ABILITY_LEVEL_INSUFFICIENT)
	}
	return nil
}
