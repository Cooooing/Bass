package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewStationMessageService,
	NewRateLimitService,
	NewStationAnnouncementService,
	NewEmailAnnouncementService,
	NewNotificationRuleService,
	NewStationDeliveryService,
	NewEmailDeliveryService,
	NewTencentSMSDeliveryService,
	NewLarkWebhookDeliveryService,
	NewOutboxService,
	NewStationTemplateService,
	NewEmailTemplateService,
	NewTencentSMSTemplateService,
	NewLarkWebhookTemplateService,
)
