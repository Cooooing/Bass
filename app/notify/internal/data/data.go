package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"
	"net/http"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/config"
	"notify/internal/data/cache"
	"notify/internal/data/channel"
	"notify/internal/data/client"
	"notify/internal/data/gen"
	"notify/internal/data/repository"
	datarpc "notify/internal/data/rpc"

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
	rpc.ProvideUserClient,
	rpc.ProvideContentClient,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.NewSQLClient,
	ProvideDatabase,
	client.NewEntClient,
	ProvideGenClient,
	ProvideRedis,
	ProvideNats,
	wire.Value(http.DefaultClient),
	client.ProvideTx,
	repository.ProviderSet,
	cache.ProviderSet,
	datarpc.ProviderSet,
	channel.NewEmailClient,
	channel.NewTencentSMSClient,
	channel.NewLarkWebhookClient,
	wire.Bind(new(contractrpc.EmailClient), new(*channel.EmailClient)),
	wire.Bind(new(contractrpc.TencentSMSClient), new(*channel.TencentSMSClient)),
	wire.Bind(new(contractrpc.LarkWebhookClient), new(*channel.LarkWebhookClient)),
)

func ProvideRedis(
	c *config.Bootstrap,
) *common.Redis {
	return c.GetRedis()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideConsul(
	c *config.Bootstrap,
) *common.Consul {
	return c.GetConsul()
}

func ProvideNats(
	c *config.Bootstrap,
) *common.Nats {
	return c.GetNats()
}
