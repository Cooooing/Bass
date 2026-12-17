package repository

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewOutboxEventRepo,
	NewNotificationStationAnnouncementRepo,
	NewNotificationEmailAnnouncementRepo,
	NewInboxEventRepo,
	NewNotificationEmailDeliveryRepo,
	NewNotificationEmailTemplateRepo,
	NewNotificationLarkWebhookDeliveryRepo,
	NewNotificationLarkWebhookTemplateRepo,
	NewNotificationRuleRepo,
	NewNotificationStationMessageRepo,
	NewNotificationStationTemplateRepo,
	NewNotificationStationTemplateVersionRepo,
	NewNotificationEmailTemplateVersionRepo,
	NewNotificationLarkWebhookTemplateVersionRepo,
	NewNotificationTencentSMSTemplateVersionRepo,
	NewNotificationTencentSMSDeliveryRepo,
	NewNotificationTencentSMSTemplateRepo,
)
