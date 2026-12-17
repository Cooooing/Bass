package data

import (
	"common/proto/gen/common/v1"

	"scheduler/internal/config"
	"scheduler/internal/data/client"
	"scheduler/internal/data/gen"
)

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideNats(
	c *config.Bootstrap,
) *common.Nats {
	return c.GetNats()
}

func ProvideConsul(
	c *config.Bootstrap,
) *common.Consul {
	return c.GetConsul()
}
