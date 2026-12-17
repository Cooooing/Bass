package module

import (
	commonmodule "common/pkg/module"
	"common/pkg/server"
	"common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs/internal/config"
	bbsserver "bff_bbs/internal/server"

	"github.com/go-kratos/kratos/v3/middleware"
)

type Config = commonmodule.Config[*config.Bootstrap]

type Module struct {
	Name           string
	Services       []server.Service
	UserAuthClient userv1.AuthServiceClient
}

func newModule(config *Config, services []server.Service, userAuthClient userv1.AuthServiceClient) *Module {
	return &Module{Name: config.Server().GetName(), Services: services, UserAuthClient: userAuthClient}
}

func ProvideBootstrap(c *Config) *config.Bootstrap { return c.Bootstrap() }
func ProvideCommonServer(c *Config) *common.Server { return c.Server() }

func (m *Module) HTTPMiddlewares() []middleware.Middleware {
	return bbsserver.NewHTTPAuthMiddlewares(m.UserAuthClient)
}

// Build 构造 BBS 模块并返回单体可收集的模块能力。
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
	return commonmodule.Mounted{
		Module:          module,
		Services:        module.Services,
		HTTPMiddlewares: module.HTTPMiddlewares(),
	}, func() {}, nil
}

func Descriptor() commonmodule.Descriptor {
	return commonmodule.NewDescriptor(
		Build,
		commonmodule.WithExternal(),
	)
}
