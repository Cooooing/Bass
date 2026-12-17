package usecase

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewConsumerUsecase,
	NewEmailAnnouncementUsecase,
	NewEmailDeliveryUsecase,
	NewEventUsecase,
	NewLarkWebhookDeliveryUsecase,
	NewNotifyUsecase,
	NewOutboxUsecase,
	NewRateLimitUsecase,
	NewStationAnnouncementUsecase,
	NewStationTemplateUsecase,
	NewStationDeliveryUsecase,
	NewStationMessageUsecase,
	NewTencentSMSDeliveryUsecase,
	NewTencentSMSTemplateUsecase,
	NewEmailTemplateUsecase,
	NewLarkWebhookTemplateUsecase,
	NewTemplateUsecase,
)
