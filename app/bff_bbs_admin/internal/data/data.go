package data

import (
	commonclient "common/pkg/client"
	"common/pkg/client/rpc"
	commonv1 "common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/config"
	"bff_bbs_admin/internal/data/cache"
	datarpc "bff_bbs_admin/internal/data/rpc"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的基础设施依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonclient.NewObservability,
	commonclient.NewRedisClient,
	ProvideConsul,
	ProvideRedis,
	commonclient.NewConsulClient,
	rpc.ProvideUserClient,
	rpc.ProvideSchedulerClient,
)

// ModuleProviderSet 提供不依赖服务发现的管理端数据层依赖。
var ModuleProviderSet = wire.NewSet(
	datarpc.ProviderSet,
	cache.ProviderSet,
	ProvideUserAuthClient,
)

func ProvideConsul(c *config.Bootstrap) *commonv1.Consul {
	return c.GetConsul()
}

func ProvideRedis(c *config.Bootstrap) *commonv1.Redis {
	return c.GetRedis()
}

func ProvideUserAuthClient(userClient *rpc.UserClient) userv1.AuthServiceClient {
	return userClient.Auth
}
