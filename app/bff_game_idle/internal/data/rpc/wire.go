package rpc

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewActionQueueRepo,
	NewActionRepo,
	NewAuthRepo,
	NewBackpackRepo,
	NewCharacterAbilityRepo,
	NewCharacterRepo,
	NewChatRepo,
	NewItemRepo,
	NewRegionRepo,
)
