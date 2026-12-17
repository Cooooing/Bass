package rpc

import (
	"common/pkg/client/localrpc"
	notifyv1 "common/proto/gen/notify/v1"

	"google.golang.org/grpc"
)

type NotifyClient struct {
	Outbox              notifyv1.OutboxServiceClient
	StationMessage      notifyv1.NotifyStationMessageServiceClient
	RateLimit           notifyv1.NotifyRateLimitServiceClient
	StationAnnouncement notifyv1.NotifyStationAnnouncementServiceClient
	EmailAnnouncement   notifyv1.NotifyEmailAnnouncementServiceClient
	Rule                notifyv1.NotifyNotificationRuleServiceClient
	StationDelivery     notifyv1.NotifyStationDeliveryServiceClient
	EmailDelivery       notifyv1.NotifyEmailDeliveryServiceClient
	TencentSMSDelivery  notifyv1.NotifyTencentSMSDeliveryServiceClient
	LarkWebhookDelivery notifyv1.NotifyLarkWebhookDeliveryServiceClient
	StationTemplate     notifyv1.NotifyStationTemplateServiceClient
	EmailTemplate       notifyv1.NotifyEmailTemplateServiceClient
	TencentSMSTemplate  notifyv1.NotifyTencentSMSTemplateServiceClient
	LarkWebhookTemplate notifyv1.NotifyLarkWebhookTemplateServiceClient
}

func NewNotifyClient(
	conn grpc.ClientConnInterface,
) *NotifyClient {
	return &NotifyClient{
		Outbox:              notifyv1.NewOutboxServiceClient(conn),
		StationMessage:      notifyv1.NewNotifyStationMessageServiceClient(conn),
		RateLimit:           notifyv1.NewNotifyRateLimitServiceClient(conn),
		StationAnnouncement: notifyv1.NewNotifyStationAnnouncementServiceClient(conn),
		EmailAnnouncement:   notifyv1.NewNotifyEmailAnnouncementServiceClient(conn),
		Rule:                notifyv1.NewNotifyNotificationRuleServiceClient(conn),
		StationDelivery:     notifyv1.NewNotifyStationDeliveryServiceClient(conn),
		EmailDelivery:       notifyv1.NewNotifyEmailDeliveryServiceClient(conn),
		TencentSMSDelivery:  notifyv1.NewNotifyTencentSMSDeliveryServiceClient(conn),
		LarkWebhookDelivery: notifyv1.NewNotifyLarkWebhookDeliveryServiceClient(conn),
		StationTemplate:     notifyv1.NewNotifyStationTemplateServiceClient(conn),
		EmailTemplate:       notifyv1.NewNotifyEmailTemplateServiceClient(conn),
		TencentSMSTemplate:  notifyv1.NewNotifyTencentSMSTemplateServiceClient(conn),
		LarkWebhookTemplate: notifyv1.NewNotifyLarkWebhookTemplateServiceClient(conn),
	}
}

func MountNotifyServices[T any](conn *localrpc.Conn, services []T) {
	for _, service := range services {
		conn.RegisterMatching(&notifyv1.OutboxService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyStationMessageService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyRateLimitService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyStationAnnouncementService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyEmailAnnouncementService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyNotificationRuleService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyStationDeliveryService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyEmailDeliveryService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyTencentSMSDeliveryService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyLarkWebhookDeliveryService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyStationTemplateService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyEmailTemplateService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyTencentSMSTemplateService_ServiceDesc, service)
		conn.RegisterMatching(&notifyv1.NotifyLarkWebhookTemplateService_ServiceDesc, service)
	}
}
