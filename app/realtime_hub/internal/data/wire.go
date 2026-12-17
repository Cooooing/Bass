package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"

	"realtime_hub/internal/data/cache"
	"realtime_hub/internal/data/event"

	"github.com/google/wire"
)

var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	commonClient.RedisProviderSet,
	nats.ProviderSet,
	commonClient.ConsulProviderSet,
	ProvideNats,
	ProvideConsul,
)

var ModuleProviderSet = wire.NewSet(
	ProvideRedis,
	ProvideBusiness,
	cache.ProviderSet,
	event.ProviderSet,
)
