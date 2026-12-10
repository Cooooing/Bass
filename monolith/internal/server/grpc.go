package server

import (
	commonclient "common/pkg/client"
	commonserver "common/pkg/server"
	servermiddleware "common/pkg/server/middleware"
	"fmt"
	"log/slog"
	"time"

	"monolith/internal/config"

	"github.com/go-kratos/kratos/contrib/middleware/validate/v3"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	ggrpc "google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

func NewGRPCServer(
	c *config.Bootstrap,
	_ *slog.Logger,
	observer *commonclient.Observer,
	services []commonserver.Service,
) *grpc.Server {
	ka := []ggrpc.ServerOption{
		ggrpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             10 * time.Second,
			PermitWithoutStream: false,
		}),
		ggrpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     300 * time.Second,
			MaxConnectionAge:      600 * time.Second,
			MaxConnectionAgeGrace: 30 * time.Second,
			Time:                  60 * time.Second,
			Timeout:               20 * time.Second,
		}),
	}
	serverOpts := []grpc.ServerOption{
		grpc.Middleware(
			servermiddleware.RequestLogContextMiddleware(),
			observer.ServerMiddleware(),
			recovery.Recovery(),
			validate.ProtoValidate(),
		),
		grpc.Options(ka...),
	}
	if c.GetGrpc().GetHost() != "" && c.GetGrpc().GetPort() != 0 {
		serverOpts = append(serverOpts, grpc.Address(fmt.Sprintf("%s:%d", c.GetGrpc().GetHost(), c.GetGrpc().GetPort())))
	}
	if c.GetGrpc().GetTimeout() != nil {
		serverOpts = append(serverOpts, grpc.Timeout(c.GetGrpc().GetTimeout().AsDuration()))
	}
	srv := grpc.NewServer(serverOpts...)
	for _, s := range services {
		s.RegisterGrpc(srv)
	}
	return srv
}
