//go:build wireinject
// +build wireinject

package module

import (
	commonmodule "common/pkg/module"
	"log/slog"

	"game_idle/internal/biz"
	"game_idle/internal/data"
	gameidleserver "game_idle/internal/server"
	"game_idle/internal/service"

	"github.com/google/wire"
)

func wireModule(config *Config, logger *slog.Logger, infrastructure *commonmodule.Infrastructure) (*Module, func(), error) {
	panic(wire.Build(ProviderSet))
}

// ProviderSet 提供挂机游戏模块的依赖项。
var ProviderSet = wire.NewSet(
	provideBootstrap,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	gameidleserver.ModuleProviderSet,
	ProvideModuleServers,
	newModule,
)
