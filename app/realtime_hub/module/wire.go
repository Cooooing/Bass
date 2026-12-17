//go:build wireinject

package module

import (
	commonmodule "common/pkg/module"
	"log/slog"

	"realtime_hub/internal/biz"
	"realtime_hub/internal/data"
	realtimeserver "realtime_hub/internal/server"
	"realtime_hub/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Infrastructure) (*Module, error) {
	panic(wire.Build(ProviderSet))
}

var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	ProvideCommonServer,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	realtimeserver.ModuleProviderSet,
	provideServers,
	newModule,
)
