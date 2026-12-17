package module

import (
	"common/pkg/client/rpc"
	commonmodule "common/pkg/module"
	commonserver "common/pkg/server"

	"notify/internal/config"
	notifyserver "notify/internal/server"

	"github.com/go-kratos/kratos/v3/transport"
)

type Config = commonmodule.Config[*config.Bootstrap]

type Module struct {
	Name     string
	Services []commonserver.Service
	Servers  []transport.Server
}

func NewModule(config *Config, services []commonserver.Service, servers []transport.Server) *Module {
	return &Module{Name: config.Server().GetName(), Services: services, Servers: servers}
}

func ProvideBootstrap(c *Config) *config.Bootstrap { return c.Bootstrap() }

func ProvideServers(
	templateInitializationServer *notifyserver.TemplateInitializationServer,
	consumerServer *notifyserver.Consumer,
	eventStreamServer *notifyserver.EventStreamServer,
) []transport.Server {
	return []transport.Server{
		templateInitializationServer,
		consumerServer,
		eventStreamServer,
	}
}

// Build 构造通知模块并返回单体可收集的模块能力。
func Build(runtime *commonmodule.Runtime, name string) (commonmodule.Mounted, func(), error) {
	values, err := runtime.Values(name)
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	moduleConfig, err := commonmodule.NewConfig(runtime.Config, values, name, func() *config.Bootstrap { return &config.Bootstrap{} })
	if err != nil {
		return commonmodule.Mounted{}, func() {}, err
	}
	module, cleanup, err := wireModule(moduleConfig, runtime.Logger, runtime.Clients, runtime.Infrastructure)
	if err != nil {
		return commonmodule.Mounted{}, cleanup, err
	}
	return commonmodule.Mounted{Module: module, Services: module.Services, Servers: module.Servers}, cleanup, nil
}

func Descriptor() commonmodule.Descriptor {
	return commonmodule.NewDescriptor(
		Build,
		commonmodule.WithLocalClient(rpc.NewNotifyClient),
		commonmodule.WithMount(rpc.MountNotifyServices),
	)
}
