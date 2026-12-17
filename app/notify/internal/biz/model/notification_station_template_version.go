package model

import "time"

// NotificationStationTemplateVersion 表示站内信模板历史版本。
type NotificationStationTemplateVersion struct {
	ID              int64
	RuleID          int64
	Version         int64
	TitleTemplate   string
	ContentTemplate string
	CreatedByID     int64
	UpdatedByID     int64
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}
