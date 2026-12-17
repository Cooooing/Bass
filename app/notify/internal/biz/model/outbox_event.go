package model

import (
	"time"

	commonenum "common/pkg/enum"
)

type OutboxEvent struct {
	ID         int64
	EventID    string
	Subject    commonenum.EventSubject
	Payload    string
	Headers    map[string]string
	Status     commonenum.OutboxEventStatus
	RetryCount int32
	LastError  *string
	UpdatedAt  *time.Time
}
