package usecase

import (
	"context"

	"bff_bbs/internal/biz/repo"
)

// SystemConfigurationUsecase 聚合各领域面向社区客户端的通用业务配置。
type SystemConfigurationUsecase struct {
	configuration repo.SystemConfigurationClient
}

func NewSystemConfigurationUsecase(configuration repo.SystemConfigurationClient) *SystemConfigurationUsecase {
	return &SystemConfigurationUsecase{configuration: configuration}
}

func (u *SystemConfigurationUsecase) GetBusinessConfiguration(ctx context.Context) (*repo.BusinessConfiguration, error) {
	return u.configuration.GetBusinessConfiguration(ctx)
}
