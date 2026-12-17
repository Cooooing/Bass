package data

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"

	"bff_bbs/internal/data/cache"
	datarpc "bff_bbs/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.RedisProviderSet,
	ProvideConsul,
	ProvideRedis,
	commonClient.ConsulProviderSet,
	rpc.RemoteProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	datarpc.ProviderSet,
	cache.ProviderSet,
)
