package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"

	"platform/internal/data/cache"
	"platform/internal/data/client"
	"platform/internal/data/event"
	"platform/internal/data/repository"
	"platform/internal/data/rpc"
	"platform/internal/data/storage"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	ProvideRedis,
	commonClient.RedisProviderSet,
	ProvideNats,
	nats.ProviderSet,
	ProvideConsul,
	commonClient.ConsulProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	commonClient.HTTPProviderSet,
	repository.ProviderSet,
	rpc.ProviderSet,
	cache.ProviderSet,
	event.ProviderSet,
	storage.ProviderSet,
)
