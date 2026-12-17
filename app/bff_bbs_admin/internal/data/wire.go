package data

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"

	"bff_bbs_admin/internal/data/cache"
	datarpc "bff_bbs_admin/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的基础设施依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.RedisProviderSet,
	ProvideConsul,
	ProvideRedis,
	commonClient.ConsulProviderSet,
	rpc.RemoteProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的管理端数据层依赖。
var ModuleProviderSet = wire.NewSet(
	datarpc.ProviderSet,
	cache.ProviderSet,
	ProvideUserAuthClient,
)
