package service

import (
	"common/pkg/server"
)

func ProvideServices(commonSystemService *CommonSystemService, pointsService *PointsService, tccPointsService *TCCPointsService, tccPointsTransferService *TCCPointsTransferService) []server.Service {
	return []server.Service{
		commonSystemService,
		pointsService,
		tccPointsService,
		tccPointsTransferService,
	}
}
