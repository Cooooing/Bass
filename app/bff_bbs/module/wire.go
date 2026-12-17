//go:build wireinject
// +build wireinject

package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	"log/slog"

	"bff_bbs/internal/biz"
	"bff_bbs/internal/data"
	"bff_bbs/internal/service"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger, *commonmodule.Clients, *commonmodule.Infrastructure) (*Module, error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供 BBS 模块的依赖项。
var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	ProvideCommonServer,
	rpc.LocalProviderSet,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	newModule,
)
