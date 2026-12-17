package data

import (
	"common/proto/gen/common/v1"

	"bff_bbs/internal/config"
)

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}
