package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"

	"content/internal/data/cache"
	"content/internal/data/client"
	"content/internal/data/event"
	"content/internal/data/repository"
	datarpc "content/internal/data/rpc"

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
	repository.ProviderSet,
	cache.ProviderSet,
	datarpc.ProviderSet,
	event.ProviderSet,
	ProvideDTMConfig,
	ProvideBusinessConfig,
	commonClient.DTMProviderSet,
	ProvideTCCBranchExecutor,
)
