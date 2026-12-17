package rpc

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewDelayedTaskClient,
	NewIPClient,
	NewLivenessSource,
	NewNotificationRateLimitClient,
)
