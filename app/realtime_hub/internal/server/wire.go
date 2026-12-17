package server

import (
	"github.com/google/wire"
)

var ServerProviderSet = wire.NewSet(
	ProvideServers,
	NewGRPCServer,
	NewHTTPServer,
	NewNotificationDeliveryConsumer,
	NewPrivateChatDeliveryConsumer,
	NewGlobalChatDeliveryConsumer,
	NewControlConsumer,
)

var ModuleProviderSet = wire.NewSet(NewNotificationDeliveryConsumer, NewPrivateChatDeliveryConsumer, NewGlobalChatDeliveryConsumer, NewControlConsumer)
