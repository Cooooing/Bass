//go:build wireinject
// +build wireinject

package module

import (
	commonmodule "common/pkg/module"
	"log/slog"

	"platform/internal/biz"
	"platform/internal/data"
	platformserver "platform/internal/server"
	"platform/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Infrastructure) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供平台模块的依赖项。
var ProviderSet = wire.NewSet(
	provideBootstrap,
	data.ModuleProviderSet,
	commonmodule.InfrastructureProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	platformserver.ModuleProviderSet,
	provideServers,
	newModule,
)
