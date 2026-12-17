package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"

	"im/internal/data/cache"
	"im/internal/data/client"
	"im/internal/data/event"
	"im/internal/data/repository"
	datarpc "im/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.RedisProviderSet,
	ProvideConsul,
	ProvideRedis,
	ProvideNats,
	commonClient.ConsulProviderSet,
	nats.ProviderSet,
	rpc.RemoteProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	ProvideDTMConfig,
	ProvideBusinessConfig,
	commonClient.DTMProviderSet,
	ProvideTCCBranchExecutor,
	repository.ProviderSet,
	cache.ProviderSet,
	datarpc.ProviderSet,
	event.ProviderSet,
)
