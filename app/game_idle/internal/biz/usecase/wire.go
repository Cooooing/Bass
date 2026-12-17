package usecase

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewCharacterAbilityUsecase, NewCharacterActionQueueCommandHandler,
	NewCharacterActionQueueUsecase, NewCharacterActionSchedulerUsecase,
	NewCharacterBackpackUsecase, NewCharacterSettlementHandler, NewCharacterStateUsecase,
	NewCharacterUsecase, NewChatUsecase, NewGameIdleEventUsecase, NewMetaActionUsecase,
	NewMetaItemUsecase, NewMetaRecipeUsecase, NewMetaRegionUsecase,
)
