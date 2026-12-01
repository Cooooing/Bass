package data

import (
	commonclient "common/pkg/client"
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"

	"realtime_node/internal/config"
	datarpc "realtime_node/internal/data/rpc"

	"github.com/google/wire"
)

var DataProviderSet = wire.NewSet(ModuleProviderSet, commonclient.NewObservability, commonclient.NewConsulClient, ProvideConsul, rpc.ProvideRealtimeHubClient)

var ModuleProviderSet = wire.NewSet(datarpc.ProviderSet)

func ProvideConsul(config *config.Bootstrap) *common.Consul {
	return config.GetConsul()
}
