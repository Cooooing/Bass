package model

import "time"

type NotificationEmailAnnouncement struct {
	ID          int64
	IsGlobal    bool
	UserIDs     []int64
	Subject     string
	HTMLBody    string
	ScheduledAt *time.Time
	CreatedByID int64
	CreatedAt   time.Time
}
