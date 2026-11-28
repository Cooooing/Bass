package module

import (
	commonmodule "common/pkg/module"
	commonserver "common/pkg/server"

	"bff_bbs_admin/internal/config"
	"bff_bbs_admin/internal/service"

	"github.com/google/wire"
)

// ProviderSet 提供管理 BFF 模块的依赖项。
var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	commonmodule.InfrastructureProviderSet,
	service.ServiceProviderSet,
	newModule,
)

type Config = commonmodule.Config[*config.Bootstrap]

type Module struct {
	Name     string
	Services []commonserver.Service
}

func newModule(config *Config, services []commonserver.Service) *Module {
	return &Module{Name: config.Server().GetName(), Services: services}
}

func ProvideBootstrap(c *Config) *config.Bootstrap { return c.Bootstrap() }

// Build 构造管理 BFF 模块并返回单体可收集的模块能力。
func Build(runtime *commonmodule.Runtime, name string) (commonmodule.Mounted, func(), error) {
	values, err := runtime.Values(name)
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	moduleConfig, err := commonmodule.NewConfig(runtime.Config, values, name, func() *config.Bootstrap { return &config.Bootstrap{} })
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	module, err := wireModule(moduleConfig, runtime.Logger, runtime.Infrastructure)
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	return commonmodule.Mounted{Module: module, Services: module.Services}, func() {}, nil
}

func Descriptor() commonmodule.Descriptor {
	return commonmodule.NewDescriptor(Build, commonmodule.WithExternal())
}
