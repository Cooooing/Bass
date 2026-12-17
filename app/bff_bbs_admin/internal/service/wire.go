package service

import (
	"github.com/google/wire"
)

// ServiceProviderSet 提供管理端对外服务。
var ServiceProviderSet = wire.NewSet(
	NewCommonSystemService,
	NewSystemConfigurationService,
	NewAdminAuthService,
	NewAdminRbacService,
	NewSchedulerAdminService,
	NewNotificationStationTemplateAdminService,
	NewNotificationEmailTemplateAdminService,
	NewNotificationTencentSMSTemplateAdminService,
	NewNotificationLarkWebhookTemplateAdminService,
	NewNotificationRuleAdminService,
	NewNotificationStationAnnouncementAdminService,
	NewNotificationEmailAnnouncementAdminService,
	NewNotificationStationDeliveryAdminService,
	NewNotificationEmailDeliveryAdminService,
	NewNotificationTencentSMSDeliveryAdminService,
	NewNotificationLarkWebhookDeliveryAdminService,
	ProvideServices,
)
