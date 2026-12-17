package data

import (
	"common/proto/gen/common/v1"

	"badge/internal/config"
	"badge/internal/data/client"
	"badge/internal/data/gen"
)

func ProvideDatabase(c *config.Bootstrap) *common.Database { return c.GetDatabase() }
func ProvideConsul(c *config.Bootstrap) *common.Consul     { return c.GetConsul() }
func ProvideGenClient(c *client.EntClient) *gen.Client     { return c.Client }
