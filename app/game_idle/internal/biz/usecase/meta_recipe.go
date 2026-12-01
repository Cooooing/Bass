package usecase

import (
	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	cryptorand "crypto/rand"
	"math/big"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/enum"
)

type MetaRecipeUsecase struct {
	recipeRepo contractrepository.MetaRecipeRepo
}

func NewMetaRecipeUsecase(recipeRepo contractrepository.MetaRecipeRepo) *MetaRecipeUsecase {
	return &MetaRecipeUsecase{recipeRepo: recipeRepo}
}

func (u *MetaRecipeUsecase) Refresh(ctx context.Context) error {
	return u.recipeRepo.Refresh(ctx)
}

type RollRecipeReq struct {
	RecipeID string
	// TODO 后续在这里承载角色属性、装备、Buff 等产出修正参数。
}

func (u *MetaRecipeUsecase) RollNormal(ctx context.Context, req *RollRecipeReq) (map[string]int64, error) {
	recipe, err := u.recipeRepo.Get(ctx, req.RecipeID)
	if err != nil {
		return nil, err
	}
	if recipe == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_RECIPE_INVALID)
	}

	outputs := recipe.Outputs
	itemQuantities := make(map[string]int64, len(outputs))
	for range recipe.GenerationTimes {
		cursorValue, err := cryptorand.Int(cryptorand.Reader, big.NewInt(recipe.TotalWeight))
		if err != nil {
			return nil, err
		}
		cursor := cursorValue.Int64() + 1
		left := 0
		right := len(outputs) - 1
		for left < right {
			middle := int(uint(left+right) >> 1)
			if cursor <= outputs[middle].WeightLimit {
				right = middle
			} else {
				left = middle + 1
			}
		}
		selected := outputs[left]
		if selected.ItemID == enum.ItemIDEmpty.String() {
			continue
		}
		quantityRange := selected.MaxQuantity - selected.MinQuantity + 1
		quantityOffset, err := cryptorand.Int(cryptorand.Reader, big.NewInt(quantityRange))
		if err != nil {
			return nil, err
		}
		itemQuantities[selected.ItemID] += selected.MinQuantity + quantityOffset.Int64()
	}
	return itemQuantities, nil
}
