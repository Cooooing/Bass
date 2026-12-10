package main

import (
	commonclient "common/pkg/client"
	commonserver "common/pkg/server"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"bff_bbs_admin/internal/biz/usecase"
	"bff_bbs_admin/internal/config"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/transport"
)

var (
	Name          = "bff_bbs_admin"
	Version       = "v1.0.0"
	flagConf      = "configs/config.yaml"
	flagBootstrap = "configs/bootstrap.yaml"
)

func init() {
	flag.StringVar(&flagConf, "conf", flagConf, "config path for config.yaml")
	flag.StringVar(&flagBootstrap, "bootstrap", flagBootstrap, "config path for bootstrap.yaml")
}

func newApp(c *config.Bootstrap, logger *slog.Logger, servers []transport.Server, initializationUsecase *usecase.AdminRbacInitializationUsecase, consul *commonclient.ConsulClient) *kratos.App {
	hostname, _ := os.Hostname()
	id := fmt.Sprintf("%s.%s.%s", hostname, Name, Version)
	slog.Info("start server", "id", id)
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(servers...),
		kratos.BeforeStart(initializationUsecase.Start),
		kratos.Registrar(consul.Registrar()),
	)
}

func main() {
	flag.Parse()
	c, bootstrap, cleanupConfig, err := config.NewConfig(flagBootstrap, flagConf)
	if err != nil {
		panic(err)
	}
	defer cleanupConfig()
	Name = c.GetServer().GetName()
	Version = c.GetServer().GetVersion()

	ctx := context.Background()
	shutdownTracing, err := commonclient.SetupTracing(ctx, Name, Version, c.GetTrace())
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := shutdownTracing(ctx); err != nil {
			panic(err)
		}
	}()

	logger := commonserver.NewLogger(c.GetServer(), bootstrap.GetLog())
	app, cleanup, err := wireApp(c, c.GetServer(), logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()
	if err := app.Run(); err != nil {
		panic(err)
	}
}
