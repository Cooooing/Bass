package model

import "time"

// NotificationEmailTemplateVersion 表示邮件模板历史版本。
type NotificationEmailTemplateVersion struct {
	ID              int64
	RuleID          int64
	Version         int64
	SubjectTemplate string
	BodyTemplate    string
	ContentType     string
	CreatedByID     int64
	UpdatedByID     int64
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}
