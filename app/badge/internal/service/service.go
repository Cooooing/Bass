package service

import (
	"common/pkg/server"
)

func ProvideServices(badgeService *BadgeService) []server.Service {
	return []server.Service{badgeService}
}
