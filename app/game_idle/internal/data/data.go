package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/timewheel"
	"common/proto/gen/common/v1"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/config"
	"game_idle/internal/data/client"
	"game_idle/internal/data/event"
	"game_idle/internal/data/gen"
	"game_idle/internal/data/repository"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.NewObservability,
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
	timewheel.NewTimeWheel,
	ProvideNats,
	ProvideTimeWheel,
	repository.ProviderSet,
	ProvideCharacterStateRepo,
	client.ProvideTx,
	event.ProviderSet,
)

func ProvideTimeWheel(c *config.Bootstrap) *common.TimeWheel {
	return c.GetBusiness().GetTimewheel()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideCharacterStateRepo(cache *repository.CharacterStateCache) contractrepository.CharacterStateRepo {
	return cache
}

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}
