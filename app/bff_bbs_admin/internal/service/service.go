package service

import (
	"common/pkg/server"

	"github.com/google/wire"
)

// ServiceProviderSet 提供管理端对外服务。
var ServiceProviderSet = wire.NewSet(
	NewCommonSystemService,
	ProvideServices,
)

func ProvideServices(system *CommonSystemService) []server.Service {
	return []server.Service{system}
}
