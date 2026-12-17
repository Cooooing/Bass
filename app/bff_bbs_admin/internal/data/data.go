package data

import (
	"common/pkg/client/rpc"
	commonv1 "common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/config"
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
