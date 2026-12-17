package server

import (
	"github.com/google/wire"
)

// ServerProviderSet is the dependency provider set for server.
var ServerProviderSet = wire.NewSet(
	ProvideServers,
	NewConsumer,
	NewGRPCServer,
	NewHTTPServer,
	NewTemplateInitializationServer,
	NewEventStreamServer,
)

var ModuleProviderSet = wire.NewSet(NewConsumer, NewTemplateInitializationServer, NewEventStreamServer)
