package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	commonserver "common/pkg/server"

	"bff_bbs_admin/internal/biz"
	"bff_bbs_admin/internal/config"
	"bff_bbs_admin/internal/data"
	bbsadminserver "bff_bbs_admin/internal/server"
	"bff_bbs_admin/internal/service"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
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
	bbsadminserver.NewAdminRbacInitializationServer,
	newModule,
)

type Config = commonmodule.Config[*config.Bootstrap]

type Module struct {
	Name       string
	Services   []commonserver.Service
	Servers    []transport.Server
	Bootstrap  *config.Bootstrap
	UserClient *rpc.UserClient
}

func newModule(config *Config, bootstrapConfig *config.Bootstrap, services []commonserver.Service, initializationServer *bbsadminserver.AdminRbacInitializationServer, userClient *rpc.UserClient) *Module {
	return &Module{Name: config.Server().GetName(), Bootstrap: bootstrapConfig, Services: services, Servers: []transport.Server{initializationServer}, UserClient: userClient}
}

func (m *Module) HTTPMiddlewares() []middleware.Middleware {
	return bbsadminserver.NewHTTPAuthorizationMiddlewares(m.Bootstrap, m.UserClient)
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
	return commonmodule.Mounted{Module: module, Services: module.Services, Servers: module.Servers, HTTPMiddlewares: module.HTTPMiddlewares()}, func() {}, nil
}

func Descriptor() commonmodule.Descriptor {
	return commonmodule.NewDescriptor(Build, commonmodule.WithExternal())
}
