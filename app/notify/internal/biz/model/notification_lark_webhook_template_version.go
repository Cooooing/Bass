package model

import "time"

// NotificationLarkWebhookTemplateVersion 表示 Lark webhook 模板历史版本。
type NotificationLarkWebhookTemplateVersion struct {
	ID              int64
	RuleID          int64
	Version         int64
	WebhookID       string
	Token           string
	Secret          string
	MsgType         string
	ContentTemplate string
	CreatedByID     int64
	UpdatedByID     int64
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}
