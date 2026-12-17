package data

import (
	"common/proto/gen/common/v1"

	"realtime_node/internal/config"
)

func ProvideConsul(config *config.Bootstrap) *common.Consul {
	return config.GetConsul()
}
