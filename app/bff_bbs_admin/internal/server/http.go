package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	stdhttp "net/http"

	commonclient "common/pkg/client"
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonserver "common/pkg/server"
	servermiddleware "common/pkg/server/middleware"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/usecase"
	"bff_bbs_admin/internal/config"

	"github.com/go-kratos/kratos/contrib/middleware/validate/v3"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewHTTPServer(c *config.Bootstrap, logger *slog.Logger, obs *commonclient.Observer, services []commonserver.Service, userClient *rpc.UserClient, authorizationUsecase *usecase.AuthorizationUsecase) *kratoshttp.Server {
	authorizationMiddlewares := NewHTTPAuthorizationMiddlewares(userClient, authorizationUsecase)
	middlewares := []kratoshttp.ServerOption{
		kratoshttp.Filter(servermiddleware.HTTPTraceMiddleware(), servermiddleware.HTTPAccessLogMiddleware(logger)),
		kratoshttp.Middleware(
			servermiddleware.RequestLogContextMiddleware(),
			obs.ServerMiddleware(),
			recovery.Recovery(),
			authorizationMiddlewares[0],
			validate.ProtoValidate(),
		),
		kratoshttp.RequestDecoder(commonserver.ProtoJSONRequestDecoder),
		kratoshttp.ResponseEncoder(commonserver.HttpRespEncoder),
		kratoshttp.ErrorEncoder(commonserver.HttpErrorEncoder(func(_ *stdhttp.Request, _ cerrors.BusinessErrorCode, _ json.RawMessage) string { return "" })),
	}
	if c.GetHttp().GetNetwork() != "" {
		middlewares = append(middlewares, kratoshttp.Network(c.GetHttp().GetNetwork()))
	}
	if c.GetHttp().GetHost() != "" && c.GetHttp().GetPort() != 0 {
		middlewares = append(middlewares, kratoshttp.Address(fmt.Sprintf("%s:%d", c.GetHttp().GetHost(), c.GetHttp().GetPort())))
	}
	if c.GetHttp().GetTimeout() != nil {
		middlewares = append(middlewares, kratoshttp.Timeout(c.GetHttp().GetTimeout().AsDuration()))
	}
	srv := kratoshttp.NewServer(middlewares...)
	if observability := c.GetObservability(); observability != nil && observability.GetEnableMetrics() {
		srv.Handle("/metrics", promhttp.Handler())
		logger.Info("metrics endpoint registered", slog.String(constant.LogFieldPath, "/metrics"))
	}
	for _, service := range services {
		service.RegisterHTTP(srv)
	}
	return srv
}
