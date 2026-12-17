package data

import (
	"common/proto/gen/common/v1"

	"platform/internal/config"
	"platform/internal/data/client"
	"platform/internal/data/gen"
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
