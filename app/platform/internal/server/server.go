package server

import (
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

func ProvideServers(
	grpcServer *grpc.Server,
	httpServer *http.Server,
	assetEventConsumerServer *AssetEventConsumerServer,
	ipResolutionBootstrapServer *IPResolutionBootstrapServer,
) []transport.Server {
	return []transport.Server{
		grpcServer,
		httpServer,
		assetEventConsumerServer,
		ipResolutionBootstrapServer,
	}
}
