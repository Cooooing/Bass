package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"

	"im/internal/config"
	"im/internal/data/cache"
	"im/internal/data/client"
	"im/internal/data/event"
	"im/internal/data/gen"
	"im/internal/data/repository"
	datarpc "im/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.NewObservability,
	commonClient.NewRedisClient,
	ProvideConsul,
	ProvideRedis,
	ProvideNats,
	commonClient.NewConsulClient,
	nats.NewClient,
	rpc.ProvideUserClient,
	rpc.ProvidePlatformClient,
	rpc.ProvideEconomyClient,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.NewSQLClient,
	ProvideDatabase,
	client.NewEntClient,
	ProvideGenClient,
	ProvideDTMConfig,
	ProvideBusinessConfig,
	commonClient.NewDTMClient,
	commonClient.NewTCCBranchCaller,
	ProvideTCCBranchExecutor,
	client.ProvideTx,
	repository.ProviderSet,
	cache.ProviderSet,
	datarpc.ProviderSet,
	event.ProviderSet,
)

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideRedis(c *config.Bootstrap) *common.Redis             { return c.GetRedis() }
func ProvideDTMConfig(c *config.Bootstrap) *common.DTM           { return c.GetDtm() }
func ProvideBusinessConfig(c *config.Bootstrap) *config.Business { return c.GetBusiness() }

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideTCCBranchExecutor(sqlClient *commonClient.SQLClient, entClient *client.EntClient, dtm *commonClient.DTMClient) (commonClient.TCCBranchExecutor, error) {
	return commonClient.NewTCCBranchExecutor(dtm, sqlClient.DB, sqlClient.Driver, entClient.ClientFromTx)
}
