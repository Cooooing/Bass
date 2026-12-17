package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewCharacterService,
	NewCharacterAbilityService,
	NewCharacterBackpackService,
	NewCharacterActionQueueService,
	NewChatService,
	NewMetaRegionService,
	NewMetaActionService,
	NewMetaItemService,
	NewMetaRecipeService,
)
