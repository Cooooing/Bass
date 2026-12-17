package channel

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewEmailUsecase,
	NewLarkWebhookUsecase,
	NewStationUsecase,
	NewTencentSMSUsecase,
)
