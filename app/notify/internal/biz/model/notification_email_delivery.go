package model

import (
	"time"

	notifyenum "notify/internal/enum"
)

type NotificationEmailDelivery struct {
	ID                int64
	EventID           string
	BatchID           int64
	NotificationType  notifyenum.NotificationType
	ReceiverID        *int64
	ToEmail           string
	Subject           string
	Body              string
	ContentType       string
	Status            notifyenum.NotificationChannelStatus
	ProviderMessageID *string
	ProviderResp      *string
	SentAt            *time.Time
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}
