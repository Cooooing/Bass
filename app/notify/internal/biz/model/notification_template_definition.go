package model

import (
	notifyenum "notify/internal/enum"
)

type NotificationTemplateDefinition struct {
	NotificationType notifyenum.NotificationType
	Channel          notifyenum.NotificationChannel
	Language         notifyenum.Language
	Enabled          bool

	StationTemplate     *NotificationStationTemplateDefinition
	EmailTemplate       *NotificationEmailTemplateDefinition
	TencentSMSTemplate  *NotificationTencentSMSTemplateDefinition
	LarkWebhookTemplate *NotificationLarkWebhookTemplateDefinition
}

type NotificationStationTemplateDefinition struct {
	TitleTemplate   string
	ContentTemplate string
}

type NotificationEmailTemplateDefinition struct {
	SubjectTemplate string
	BodyTemplate    string
	ContentType     string
}

type NotificationTencentSMSTemplateDefinition struct {
	SMSSDKAppID        string
	SignName           string
	ProviderTemplateID string
	ParamTemplates     []string
}

type NotificationLarkWebhookTemplateDefinition struct {
	WebhookID       string
	Token           string
	Secret          string
	MsgType         string
	ContentTemplate string
}
