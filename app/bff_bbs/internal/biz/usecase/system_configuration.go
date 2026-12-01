package usecase

import (
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

// SystemConfigurationUsecase 聚合各领域面向社区客户端的通用业务配置。
type SystemConfigurationUsecase struct {
	configuration contractrpc.SystemConfigurationClient
}

func NewSystemConfigurationUsecase(configuration contractrpc.SystemConfigurationClient) *SystemConfigurationUsecase {
	return &SystemConfigurationUsecase{configuration: configuration}
}

func (u *SystemConfigurationUsecase) GetBusinessConfiguration(ctx context.Context) (*contractrpc.BusinessConfiguration, error) {
	return u.configuration.GetBusinessConfiguration(ctx)
}
