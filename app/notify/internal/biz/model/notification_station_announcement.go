package model

import (
	"time"
)

type NotificationStationAnnouncement struct {
	ID          int64
	IsGlobal    bool
	UserIDs     []int64
	Title       string
	Content     string
	ScheduledAt *time.Time
	CreatedByID int64
	CreatedAt   time.Time
}
