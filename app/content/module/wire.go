//go:build wireinject
// +build wireinject

package module

import (
	commonClient "common/pkg/client"
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	"log/slog"

	"content/internal/biz"
	"content/internal/data"
	"content/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Clients, *commonmodule.Infrastructure) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供内容模块的依赖项。
var ProviderSet = wire.NewSet(
	provideBootstrap,
	provideCommonServer,
	rpc.LocalProviderSet,
	commonmodule.InfrastructureProviderSet,
	provideConsulConfig,
	commonClient.ConsulProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	newModule,
)
