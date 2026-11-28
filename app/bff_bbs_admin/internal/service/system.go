package service

import (
	commonv1 "common/proto/gen/common/v1"
	"context"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// CommonSystemService 提供管理 BFF 的基础健康检查。
type CommonSystemService struct {
	commonv1.UnimplementedCommonSystemServiceServer
}

func NewCommonSystemService() *CommonSystemService {
	return &CommonSystemService{}
}

func (s *CommonSystemService) RegisterGrpc(gs *grpc.Server) {
	commonv1.RegisterCommonSystemServiceServer(gs, s)
}

func (s *CommonSystemService) RegisterHTTP(hs *http.Server) {
	commonv1.RegisterCommonSystemServiceHTTPServer(hs, s)
}

func (s *CommonSystemService) HealthSystem(ctx context.Context, req *commonv1.HealthSystem_Req) (*commonv1.HealthSystem_Resp, error) {
	return &commonv1.HealthSystem_Resp{Message: "ok"}, nil
}
