package data

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"

	"badge/internal/data/client"
	"badge/internal/data/repository"
	datarpc "badge/internal/data/rpc"

	"github.com/google/wire"
)

var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	ProvideConsul,
	commonClient.ConsulProviderSet,
	rpc.RemoteProviderSet,
)

var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	repository.ProviderSet,
	datarpc.ProviderSet,
)
