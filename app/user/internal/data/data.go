package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"

	"user/internal/config"
	"user/internal/data/cache"
	"user/internal/data/client"
	"user/internal/data/event"
	"user/internal/data/gen"
	"user/internal/data/repository"
	datarpc "user/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.NewObservability,
	commonClient.NewRedisClient,
	nats.NewClient,
	ProvideConsul,
	commonClient.NewConsulClient,
	rpc.ProvideNotifyClient,
	rpc.ProvidePlatformClient,
	rpc.ProvideSchedulerClient,
	rpc.ProvideContentClient,
	rpc.ProvideIMClient,
	rpc.ProvideEconomyClient,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.NewSQLClient,
	ProvideDatabase,
	client.NewEntClient,
	ProvideGenClient,
	ProvideRedis,
	ProvideNats,
	ProvideBusinessConfig,
	ProvideDTMConfig,
	commonClient.NewDTMClient,
	commonClient.NewTCCBranchCaller,
	ProvideTCCBranchExecutor,
	client.ProvideTx,
	repository.ProviderSet,
	datarpc.ProviderSet,
	cache.ProviderSet,
	event.ProviderSet,
)

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideBusinessConfig(c *config.Bootstrap) *config.Business {
	return c.GetBusiness()
}

func ProvideDTMConfig(c *config.Bootstrap) *common.DTM { return c.GetDtm() }

func ProvideTCCBranchExecutor(sqlClient *commonClient.SQLClient, entClient *client.EntClient, dtm *commonClient.DTMClient) (commonClient.TCCBranchExecutor, error) {
	return commonClient.NewTCCBranchExecutor(dtm, sqlClient.DB, sqlClient.Driver, entClient.ClientFromTx)
}
