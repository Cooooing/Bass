package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"

	"user/internal/data/cache"
	"user/internal/data/client"
	"user/internal/data/event"
	"user/internal/data/repository"
	datarpc "user/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.RedisProviderSet,
	nats.ProviderSet,
	ProvideConsul,
	commonClient.ConsulProviderSet,
	rpc.RemoteProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	ProvideRedis,
	ProvideNats,
	ProvideBusinessConfig,
	ProvideDTMConfig,
	commonClient.DTMProviderSet,
	ProvideTCCBranchExecutor,
	repository.ProviderSet,
	datarpc.ProviderSet,
	cache.ProviderSet,
	event.ProviderSet,
)
