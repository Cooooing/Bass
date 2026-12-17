package server

import (
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

func ProvideServers(
	grpcServer *grpc.Server,
	httpServer *http.Server,
	templateInitializationServer *TemplateInitializationServer,
	consumerServer *Consumer,
	eventStreamServer *EventStreamServer,
) []transport.Server {
	return []transport.Server{
		templateInitializationServer,
		grpcServer,
		httpServer,
		consumerServer,
		eventStreamServer,
	}
}
