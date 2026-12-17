package client

import "github.com/google/wire"

var ConsulProviderSet = wire.NewSet(
	NewConsulClient,
)

var ObservabilityProviderSet = wire.NewSet(
	NewObservability,
)

var RedisProviderSet = wire.NewSet(
	NewRedisClient,
)

var SQLProviderSet = wire.NewSet(
	NewSQLClient,
)

var DTMProviderSet = wire.NewSet(
	NewDTMClient,
	NewTCCBranchCaller,
)

var HTTPProviderSet = wire.NewSet(
	NewHttpClient,
)

var WorkerPoolProviderSet = wire.NewSet(
	NewWorkerPool,
)
