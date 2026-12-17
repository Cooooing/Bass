package model

import "time"

// NotificationTencentSMSTemplateVersion 表示腾讯云短信模板历史版本。
type NotificationTencentSMSTemplateVersion struct {
	ID                 int64
	RuleID             int64
	Version            int64
	SMSSDKAppID        string
	SignName           string
	ProviderTemplateID string
	ParamTemplates     []string
	CreatedByID        int64
	UpdatedByID        int64
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
}
