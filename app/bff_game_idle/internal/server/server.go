package server

import (
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

func ProvideServers(
	webSocketManagerServer *WebSocketManagerServer,
	grpcServer *grpc.Server,
	httpServer *http.Server,
) []transport.Server {
	return []transport.Server{
		webSocketManagerServer,
		grpcServer,
		httpServer,
	}
}
