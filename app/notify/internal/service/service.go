package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	stationMessageService *StationMessageService,
	rateLimitService *RateLimitService,
	announcementService *StationAnnouncementService,
	emailAnnouncementService *EmailAnnouncementService,
	notificationRuleService *NotificationRuleService,
	stationDeliveryService *StationDeliveryService,
	emailDeliveryService *EmailDeliveryService,
	tencentSMSDeliveryService *TencentSMSDeliveryService,
	larkWebhookDeliveryService *LarkWebhookDeliveryService,
	outboxService *OutboxService,
	stationTemplateService *StationTemplateService,
	emailTemplateService *EmailTemplateService,
	tencentSMSTemplateService *TencentSMSTemplateService,
	larkWebhookTemplateService *LarkWebhookTemplateService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		stationMessageService,
		rateLimitService,
		announcementService,
		emailAnnouncementService,
		notificationRuleService,
		stationDeliveryService,
		emailDeliveryService,
		tencentSMSDeliveryService,
		larkWebhookDeliveryService,
		outboxService,
		stationTemplateService,
		emailTemplateService,
		tencentSMSTemplateService,
		larkWebhookTemplateService,
	}
}
