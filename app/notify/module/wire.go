//go:build wireinject
// +build wireinject

package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	"log/slog"

	"notify/internal/biz"
	"notify/internal/data"
	notifyserver "notify/internal/server"
	"notify/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Clients, *commonmodule.Infrastructure) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供通知模块的依赖项。
var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	rpc.LocalProviderSet,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	notifyserver.ModuleProviderSet,
	ProvideServers,
	NewModule,
)
