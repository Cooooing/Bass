//go:build wireinject
// +build wireinject

package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	"log/slog"

	"scheduler/internal/biz"
	"scheduler/internal/data"
	schedulerserver "scheduler/internal/server"
	"scheduler/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Clients, *commonmodule.Infrastructure) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供调度模块的依赖项。
var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	ProvideCommonServer,
	rpc.LocalProviderSet,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	schedulerserver.ModuleProviderSet,
	ProvideServers,
	NewModule,
)
