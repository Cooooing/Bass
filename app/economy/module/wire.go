//go:build wireinject
// +build wireinject

package module

import (
	"economy/internal/biz"
	"economy/internal/data"
	"economy/internal/service"
	"log/slog"

	"github.com/google/wire"
)

func wireModule(*Config, *slog.Logger) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供资产模块的依赖项。
var ProviderSet = wire.NewSet(
	provideBootstrap,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	newModule,
)
