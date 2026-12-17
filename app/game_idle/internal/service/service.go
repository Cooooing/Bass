package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	characterService *CharacterService,
	characterAbilityService *CharacterAbilityService,
	backpackService *CharacterBackpackService,
	actionQueueService *CharacterActionQueueService,
	chatService *ChatService,
	regionService *MetaRegionService,
	actionService *MetaActionService,
	itemService *MetaItemService,
	recipeService *MetaRecipeService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		characterService,
		characterAbilityService,
		backpackService,
		actionQueueService,
		chatService,
		regionService,
		actionService,
		itemService,
		recipeService,
	}
}
