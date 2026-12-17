package data

import (
	"common/proto/gen/common/v1"

	"notify/internal/config"
	"notify/internal/data/client"
	"notify/internal/data/gen"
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
