//go:build wireinject
// +build wireinject

package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	"log/slog"

	"badge/internal/biz"
	"badge/internal/data"
	"badge/internal/service"

	"github.com/google/wire"
)

// ProviderSet 提供资产模块的依赖项。
var ProviderSet = wire.NewSet(
	provideBootstrap,
	data.ModuleProviderSet,
	rpc.LocalProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	newModule,
)

func wireModule(*Config, *slog.Logger, *commonmodule.Clients) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}
