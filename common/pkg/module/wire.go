package module

import (
	"github.com/google/wire"
)

// InfrastructureProviderSet 提供模块化单体模式下复用的基础设施客户端。
var InfrastructureProviderSet = wire.NewSet(
	ProvideObserver,
	ProvideRedisClient,
	ProvideNatsClient,
)
