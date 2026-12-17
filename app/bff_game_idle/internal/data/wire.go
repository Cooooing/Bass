package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"

	"bff_game_idle/internal/data/cache"
	"bff_game_idle/internal/data/event"
	datarpc "bff_game_idle/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	ProvideConsul,
	ProvideNats,
	ProvideRedis,
	commonClient.ConsulProviderSet,
	commonClient.RedisProviderSet,
	nats.ProviderSet,
	rpc.RemoteProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	ProvideUserAuthClient,
	datarpc.ProviderSet,
	event.ProviderSet,
	cache.ProviderSet,
)
