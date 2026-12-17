package data

import (
	"common/proto/gen/common/v1"

	"realtime_hub/internal/config"
)

func ProvideRedis(config *config.Bootstrap) *common.Redis {
	return config.GetRedis()
}

func ProvideBusiness(config *config.Bootstrap) *config.Business {
	return config.GetBusiness()
}

func ProvideNats(config *config.Bootstrap) *common.Nats {
	return config.GetNats()
}

func ProvideConsul(config *config.Bootstrap) *common.Consul {
	return config.GetConsul()
}
