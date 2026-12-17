package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	ipResolutionService *IPResolutionService,
	assetService *AssetService,
	holidayService *HolidayService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		ipResolutionService,
		assetService,
		holidayService,
	}
}
