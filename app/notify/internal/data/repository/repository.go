package repository

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewInboxEventRepo,
	NewNotificationEmailDeliveryRepo,
	NewNotificationEmailTemplateRepo,
	NewNotificationLarkWebhookDeliveryRepo,
	NewNotificationLarkWebhookTemplateRepo,
	NewNotificationRuleRepo,
	NewNotificationStationMessageRepo,
	NewNotificationStationTemplateRepo,
	NewNotificationTencentSMSDeliveryRepo,
	NewNotificationTencentSMSTemplateRepo,
)
