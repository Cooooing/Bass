package repository

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewCharacterAbilityRepo,
	NewCharacterActionQueueRepo,
	NewCharacterBackpackRepo,
	NewCharacterRepo,
	NewCharacterSessionRepo,
	NewCharacterStateCache,
	NewChatMessageRepo,
	NewMetaActionRepo,
	NewMetaItemRepo,
	NewMetaRecipeRepo,
	NewMetaRegionRepo,
)
