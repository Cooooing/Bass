package server

import (
	"context"

	"bff_bbs_admin/internal/biz/usecase"
)

// AdminRbacInitializationServer 在 HTTP 服务启动前初始化管理端 RBAC 基础设施。
type AdminRbacInitializationServer struct {
	initializationUsecase *usecase.AdminRbacInitializationUsecase
}

func NewAdminRbacInitializationServer(initializationUsecase *usecase.AdminRbacInitializationUsecase) *AdminRbacInitializationServer {
	return &AdminRbacInitializationServer{initializationUsecase: initializationUsecase}
}

func (s *AdminRbacInitializationServer) Start(ctx context.Context) error {
	return s.initializationUsecase.Start(ctx)
}

func (s *AdminRbacInitializationServer) Stop(ctx context.Context) error {
	return s.initializationUsecase.Stop(ctx)
}
