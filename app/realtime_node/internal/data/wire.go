package data

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"

	datarpc "realtime_node/internal/data/rpc"

	"github.com/google/wire"
)

var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.ConsulProviderSet,
	ProvideConsul,
	rpc.RemoteProviderSet,
)

var ModuleProviderSet = wire.NewSet(
	datarpc.ProviderSet,
)
