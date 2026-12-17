package server

import (
	"github.com/google/wire"
)

var ServerProviderSet = wire.NewSet(
	ProvideServers,
	NewGRPCServer,
	NewHTTPServer,
	NewSchedulerTaskServer,
)

var ModuleProviderSet = wire.NewSet(NewSchedulerTaskServer)
