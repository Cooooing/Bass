package module

import (
	"context"

	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	commonserver "common/pkg/server"

	"bff_bbs_admin/internal/server"

	"bff_bbs_admin/internal/biz"
	"bff_bbs_admin/internal/biz/usecase"
	"bff_bbs_admin/internal/config"
	"bff_bbs_admin/internal/data"
	"bff_bbs_admin/internal/service"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/google/wire"
)

// ProviderSet 提供管理 BFF 模块的依赖项。
var ProviderSet = wire.NewSet(
	ProvideBootstrap,
	rpc.LocalProviderSet,
	commonmodule.InfrastructureProviderSet,
	data.ModuleProviderSet,
	biz.BizProviderSet,
	service.ServiceProviderSet,
	newModule,
)

type Config = commonmodule.Config[*config.Bootstrap]

type Module struct {
	Name                  string
	Services              []commonserver.Service
	UserClient            *rpc.UserClient
	AuthorizationUsecase  *usecase.AuthorizationUsecase
	InitializationUsecase *usecase.AdminRbacInitializationUsecase
}

func newModule(config *Config, services []commonserver.Service, initializationUsecase *usecase.AdminRbacInitializationUsecase, userClient *rpc.UserClient, authorizationUsecase *usecase.AuthorizationUsecase) *Module {
	return &Module{Name: config.Server().GetName(), Services: services, UserClient: userClient, AuthorizationUsecase: authorizationUsecase, InitializationUsecase: initializationUsecase}
}

func (m *Module) HTTPMiddlewares() []middleware.Middleware {
	return server.NewHTTPAuthorizationMiddlewares(m.UserClient, m.AuthorizationUsecase)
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
	module, err := wireModule(moduleConfig, runtime.Logger, runtime.Clients, runtime.Infrastructure)
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	return commonmodule.Mounted{Module: module, Services: module.Services, BeforeStart: []func(context.Context) error{module.InitializationUsecase.Start}, HTTPMiddlewares: module.HTTPMiddlewares()}, func() {}, nil
}

func Descriptor() commonmodule.Descriptor {
	return commonmodule.NewDescriptor(Build, commonmodule.WithExternal())
}
