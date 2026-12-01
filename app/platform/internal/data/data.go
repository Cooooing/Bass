package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/proto/gen/common/v1"

	"platform/internal/config"
	"platform/internal/data/cache"
	"platform/internal/data/client"
	"platform/internal/data/event"
	"platform/internal/data/gen"
	"platform/internal/data/repository"
	"platform/internal/data/rpc"
	"platform/internal/data/storage"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.NewObservability,
	ProvideRedis,
	commonClient.NewRedisClient,
	ProvideNats,
	nats.NewClient,
	ProvideConsul,
	commonClient.NewConsulClient,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.NewSQLClient,
	ProvideDatabase,
	client.NewEntClient,
	ProvideGenClient,
	commonClient.NewHttpClient,
	client.ProvideTx,
	repository.ProviderSet,
	rpc.ProviderSet,
	cache.ProviderSet,
	event.ProviderSet,
	storage.ProviderSet,
)

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}
