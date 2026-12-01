package service

import (
	"common/pkg/server"

	"github.com/google/wire"
)

// ServiceProviderSet 提供管理端对外服务。
var ServiceProviderSet = wire.NewSet(
	NewCommonSystemService,
	NewSystemConfigurationService,
	NewAdminAuthService,
	NewAdminRbacService,
	ProvideServices,
)

func ProvideServices(system *CommonSystemService, configuration *SystemConfigurationService, auth *AdminAuthService, rbac *AdminRbacService) []server.Service {
	return []server.Service{system, configuration, auth, rbac}
}
