package service

import (
	"common/pkg/server"
)

func ProvideServices(
	system *CommonSystemService,
	configuration *SystemConfigurationService,
	auth *AdminAuthService,
	rbac *AdminRbacService,
	scheduler *SchedulerAdminService,
	stationTemplate *NotificationStationTemplateAdminService,
	emailTemplate *NotificationEmailTemplateAdminService,
	tencentSMSTemplate *NotificationTencentSMSTemplateAdminService,
	larkWebhookTemplate *NotificationLarkWebhookTemplateAdminService,
	notificationRule *NotificationRuleAdminService,
	notificationAnnouncement *NotificationStationAnnouncementAdminService,
	notificationEmailAnnouncement *NotificationEmailAnnouncementAdminService,
	notificationStationDelivery *NotificationStationDeliveryAdminService,
	notificationEmailDelivery *NotificationEmailDeliveryAdminService,
	notificationTencentSMSDelivery *NotificationTencentSMSDeliveryAdminService,
	notificationLarkWebhookDelivery *NotificationLarkWebhookDeliveryAdminService,
) []server.Service {
	return []server.Service{system, configuration, auth, rbac, stationTemplate, emailTemplate, tencentSMSTemplate, larkWebhookTemplate, notificationRule, notificationAnnouncement, notificationEmailAnnouncement, notificationStationDelivery, notificationEmailDelivery, notificationTencentSMSDelivery, notificationLarkWebhookDelivery, scheduler}
}
