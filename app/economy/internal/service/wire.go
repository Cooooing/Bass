package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewPointsService,
	NewTCCPointsService,
	NewTCCPointsTransferService,
)
