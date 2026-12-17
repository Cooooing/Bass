package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationStationMessageRepo interface {
	Save(ctx context.Context, message *model.NotificationStationMessage) (*model.NotificationStationMessage, error)
	Get(ctx context.Context, req *NotificationStationMessageReq) (*model.NotificationStationMessage, error)
	List(ctx context.Context, req *NotificationStationMessageReq) ([]*model.NotificationStationMessage, error)
	Map(ctx context.Context, req *NotificationStationMessageReq) (map[int64]*model.NotificationStationMessage, error)
	Count(ctx context.Context, req *NotificationStationMessageReq) (int, error)
	Page(ctx context.Context, req *NotificationStationMessageReq, page *commonmodel.PageReq) (*NotificationStationMessagePageResp, error)
	Exist(ctx context.Context, req *NotificationStationMessageReq) (bool, error)
	MarkRead(ctx context.Context, req *NotificationStationMessageMarkReadReq) (int, error)
	CountUnread(ctx context.Context, receiverID int64) (int, error)
}

type NotificationStationMessagePageResp struct {
	Rows []*model.NotificationStationMessage
	Page *commonmodel.PageResp
}

type NotificationStationMessageMarkReadReq struct {
	ReceiverID int64
	IDs        []int64
	StartTime  *time.Time
	EndTime    *time.Time
}

type NotificationStationMessageReq struct {
	Page             *commonmodel.PageReq
	ID               *int64
	IDs              []int64
	EventIDs         []string
	ReceiverID       *int64
	NotificationType *notifyenum.NotificationType
	Unread           *bool
	EventID          *string
	BatchID          *int64
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
	Status           *notifyenum.NotificationChannelStatus
}
