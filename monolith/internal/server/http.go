package server

import (
	commonclient "common/pkg/client"
	commonserver "common/pkg/server"
	servermiddleware "common/pkg/server/middleware"
	cerrors "common/proto/gen/common/errors/v1"
	"encoding/json"
	"fmt"
	"log/slog"
	stdhttp "net/http"

	"monolith/internal/config"

	"github.com/go-kratos/kratos/contrib/middleware/validate/v3"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewHTTPServer(
	c *config.Bootstrap,
	logger *slog.Logger,
	observer *commonclient.Observer,
	services []commonserver.Service,
	moduleMiddlewares []middleware.Middleware,
) *kratoshttp.Server {
	var middlewares []middleware.Middleware
	middlewares = append(middlewares,
		servermiddleware.RequestLogContextMiddleware(),
		observer.ServerMiddleware(),
		recovery.Recovery(),
	)
	middlewares = append(middlewares, moduleMiddlewares...)
	middlewares = append(middlewares, validate.ProtoValidate())

	var opts = []kratoshttp.ServerOption{
		kratoshttp.Filter(servermiddleware.HTTPTraceMiddleware(), servermiddleware.HTTPAccessLogMiddleware(logger)),
		kratoshttp.Middleware(middlewares...),
		kratoshttp.RequestDecoder(commonserver.ProtoJSONRequestDecoder),
		kratoshttp.ResponseEncoder(commonserver.HttpRespEncoder),
		kratoshttp.ErrorEncoder(commonserver.HttpErrorEncoder(func(_ *stdhttp.Request, _ cerrors.BusinessErrorCode, _ json.RawMessage) string {
			return ""
		})),
	}
	if c.GetHttp().GetNetwork() != "" {
		opts = append(opts, kratoshttp.Network(c.GetHttp().GetNetwork()))
	}
	if c.GetHttp().GetHost() != "" && c.GetHttp().GetPort() != 0 {
		opts = append(opts, kratoshttp.Address(fmt.Sprintf("%s:%d", c.GetHttp().GetHost(), c.GetHttp().GetPort())))
	}
	if c.GetHttp().GetTimeout() != nil {
		opts = append(opts, kratoshttp.Timeout(c.GetHttp().GetTimeout().AsDuration()))
	}
	srv := kratoshttp.NewServer(opts...)
	if c.GetObservability() != nil && c.GetObservability().GetEnableMetrics() {
		srv.Handle("/metrics", promhttp.Handler())
		logger.Info("metrics endpoint registered", "path", "/metrics")
	}
	for _, s := range services {
		s.RegisterHTTP(srv)
	}
	return srv
}
