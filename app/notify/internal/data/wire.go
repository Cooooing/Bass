package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/rpc"
	"net/http"

	contractrpc "notify/internal/biz/contract/rpc"
	"notify/internal/data/cache"
	"notify/internal/data/channel"
	"notify/internal/data/client"
	"notify/internal/data/event"
	"notify/internal/data/repository"
	datarpc "notify/internal/data/rpc"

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
	wire.Value(http.DefaultClient),
	repository.ProviderSet,
	cache.ProviderSet,
	datarpc.ProviderSet,
	event.ProviderSet,
	channel.ProviderSet,
	wire.Bind(new(contractrpc.EmailClient), new(*channel.EmailClient)),
	wire.Bind(new(contractrpc.TencentSMSClient), new(*channel.TencentSMSClient)),
	wire.Bind(new(contractrpc.LarkWebhookClient), new(*channel.LarkWebhookClient)),
)
