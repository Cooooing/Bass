package module

import (
	"github.com/google/wire"
)

// ProviderSet 提供模块化单体的通用装配依赖。
var ProviderSet = wire.NewSet(
	ProvideRegistry,
	ProvideServices,
	ProvideHTTPMiddlewares,
	ProvideBeforeStart,
	ProvideObserver,
)
