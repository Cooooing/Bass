package biz

import (
	commonclient "common/pkg/client"
	"common/proto/gen/common/v1"

	"bff_game_idle/internal/biz/usecase"
	"bff_game_idle/internal/biz/usecase/command"
	"bff_game_idle/internal/biz/usecase/event"
	"bff_game_idle/internal/config"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	ProvideWebSocketEventHandlers,
	ProvideWebSocketCommandHandlers,
	ProvideWebSocketWorkerPool,
	commonclient.WorkerPoolProviderSet,
	usecase.ProviderSet,
	command.ProviderSet,
	event.ProviderSet,
)

func ProvideWebSocketWorkerPool(c *config.Bootstrap) *common.WorkerPool {
	return c.GetBusiness().GetWebsocket().GetWorkerPool()
}

func ProvideWebSocketEventHandlers(
	actionCompletedHandler *event.ActionCompletedHandler,
	actionQueueUpdatedHandler *event.ActionQueueUpdatedHandler,
	abilityLeveledUpHandler *event.AbilityLeveledUpHandler,
	chatMessageHandler *event.ChatMessageHandler,
	closeSessionHandler *event.CloseSessionHandler,
) usecase.WebSocketEventHandlers {
	return usecase.WebSocketEventHandlers{
		actionCompletedHandler.Type():    actionCompletedHandler,
		actionQueueUpdatedHandler.Type(): actionQueueUpdatedHandler,
		abilityLeveledUpHandler.Type():   abilityLeveledUpHandler,
		chatMessageHandler.Type():        chatMessageHandler,
		closeSessionHandler.Type():       closeSessionHandler,
	}
}

func ProvideWebSocketCommandHandlers(
	chatMessageSendHandler *command.ChatMessageSendHandler,
	actionAddHandler *command.ActionAddHandler,
	actionClearHandler *command.ActionClearHandler,
	actionMoveHandler *command.ActionMoveHandler,
	actionRemoveHandler *command.ActionRemoveHandler,
	initGetHandler *command.InitGetHandler,
	configGetHandler *command.ConfigGetHandler,
	configVersionHandler *command.ConfigVersionHandler,
	actionDetailGetHandler *command.ActionDetailGetHandler,
	characterOnlineHandler *command.CharacterOnlineHandler,
) usecase.WebSocketCommandHandlers {
	return usecase.WebSocketCommandHandlers{
		chatMessageSendHandler.Type(): chatMessageSendHandler,
		actionAddHandler.Type():       actionAddHandler,
		actionClearHandler.Type():     actionClearHandler,
		actionMoveHandler.Type():      actionMoveHandler,
		actionRemoveHandler.Type():    actionRemoveHandler,
		initGetHandler.Type():         initGetHandler,
		configGetHandler.Type():       configGetHandler,
		configVersionHandler.Type():   configVersionHandler,
		actionDetailGetHandler.Type(): actionDetailGetHandler,
		characterOnlineHandler.Type(): characterOnlineHandler,
	}
}
