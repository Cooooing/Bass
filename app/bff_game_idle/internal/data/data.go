package data

import (
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_game_idle/internal/config"
)

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}

func ProvideUserAuthClient(userClient *rpc.UserClient) userv1.AuthServiceClient {
	return userClient.Auth
}
