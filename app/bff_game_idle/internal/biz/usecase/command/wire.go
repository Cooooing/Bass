package command

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewChatMessageSendHandler, NewActionAddHandler, NewActionClearHandler,
	NewActionMoveHandler, NewActionRemoveHandler, NewInitGetHandler,
	NewConfigGetHandler, NewConfigVersionHandler, NewActionDetailGetHandler,
	NewCharacterOnlineHandler,
)
