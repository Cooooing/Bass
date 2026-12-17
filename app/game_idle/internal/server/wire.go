package server

import (
	"github.com/google/wire"
)

var ServerProviderSet = wire.NewSet(
	ProvideServers,
	NewGRPCServer,
	NewHTTPServer,
	NewTimeWheelServer,
	NewCharacterActionQueueServer,
)

var ModuleProviderSet = wire.NewSet(NewTimeWheelServer, NewCharacterActionQueueServer)
