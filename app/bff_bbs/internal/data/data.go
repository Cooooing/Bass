package data

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"

	"bff_bbs/internal/config"
	"bff_bbs/internal/data/cache"
	datarpc "bff_bbs/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.NewObservability,
	commonClient.NewRedisClient,
	ProvideConsul,
	ProvideRedis,
	commonClient.NewConsulClient,
	rpc.ProvideUserClient,
	rpc.ProvideContentClient,
	rpc.ProvideEconomyClient,
	rpc.ProvideNotifyClient,
	rpc.ProvidePlatformClient,
	rpc.ProvideRealtimeHubClient,
	rpc.ProvideIMClient,
	rpc.ProvideBadgeClient,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	datarpc.ProviderSet,
	cache.ProviderSet,
)

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}
