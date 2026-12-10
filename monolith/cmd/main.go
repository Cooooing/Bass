package main

import (
	commonclient "common/pkg/client"
	commonserver "common/pkg/server"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"monolith/internal/config"
	"os"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/transport"
)

var (
	Name    = "monolith"
	Version = "v1.0.0"

	flagConf      = "configs/config.yaml"
	flagBootstrap = "configs/bootstrap.yaml"
)

func init() {
	flag.StringVar(&flagConf, "conf", flagConf, "config path for config.yaml")
	flag.StringVar(&flagBootstrap, "bootstrap", flagBootstrap, "config path for bootstrap.yaml")
}

func newApp(c *config.Bootstrap, logger *slog.Logger, servers []transport.Server, beforeStart []func(context.Context) error) *kratos.App {
	hostname, _ := os.Hostname()
	id := fmt.Sprintf("%s.%s.%s", hostname, Name, Version)
	slog.Info("start monolith", "id", id)

	options := []kratos.Option{
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(servers...),
	}
	for _, hook := range beforeStart {
		options = append(options, kratos.BeforeStart(hook))
	}
	return kratos.New(options...)
}

func main() {
	flag.Parse()

	c, bc, confCleanup, err := config.LoadConfig(flagBootstrap, flagConf)
	if err != nil {
		panic(err)
	}
	defer confCleanup()

	if c.GetServer().GetName() != "" {
		Name = c.GetServer().GetName()
	}
	if c.GetServer().GetVersion() != "" {
		Version = c.GetServer().GetVersion()
	}

	logger := commonserver.NewLogger(c.GetServer(), bc.GetLog())
	shutdownTracing, err := commonclient.SetupTracing(context.Background(), Name, Version, c.GetTrace())
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := shutdownTracing(context.Background()); err != nil {
			panic(err)
		}
	}()

	app, cleanup, err := wireApp(c, c.GetServer(), logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		panic(err)
	}
}
