package service

import (
	"context"

	adminv1 "common/proto/gen/bff_bbs_admin/v1"

	"bff_bbs_admin/internal/config"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

// SystemConfigurationService 提供管理端运行时所需的展示配置。
type SystemConfigurationService struct {
	adminv1.UnimplementedSystemConfigurationServiceServer
	config *config.Bootstrap
}

func NewSystemConfigurationService(config *config.Bootstrap) *SystemConfigurationService {
	return &SystemConfigurationService{config: config}
}

func (*SystemConfigurationService) RegisterGrpc(*grpc.Server) {}

func (s *SystemConfigurationService) RegisterHTTP(server *http.Server) {
	adminv1.RegisterSystemConfigurationServiceHTTPServer(server, s)
}

func (s *SystemConfigurationService) GetBusinessConfiguration(_ context.Context, _ *adminv1.GetBusinessConfiguration_Req) (*adminv1.GetBusinessConfiguration_Resp, error) {
	authorization := s.config.GetBusiness().GetAuthorization()
	return &adminv1.GetBusinessConfiguration_Resp{Authorization: &adminv1.AuthorizationBusinessConfiguration{RootAccountName: authorization.GetRootAccount().GetUsername(), RootRoleName: authorization.GetRootRole().GetName()}}, nil
}
