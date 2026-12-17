package repository

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/model"
)

type NotificationStationAnnouncementRepo interface {
	Get(ctx context.Context, req *NotificationStationAnnouncementReq) (*model.NotificationStationAnnouncement, error)
	List(ctx context.Context, req *NotificationStationAnnouncementReq) ([]*model.NotificationStationAnnouncement, error)
	Map(ctx context.Context, req *NotificationStationAnnouncementReq) (map[int64]*model.NotificationStationAnnouncement, error)
	Page(ctx context.Context, req *NotificationStationAnnouncementReq, page *commonmodel.PageReq) (*NotificationStationAnnouncementPageResp, error)
	Count(ctx context.Context, req *NotificationStationAnnouncementReq) (int, error)
	Exist(ctx context.Context, req *NotificationStationAnnouncementReq) (bool, error)
	Create(ctx context.Context, announcement *model.NotificationStationAnnouncement) (*model.NotificationStationAnnouncement, error)
	DeleteByID(ctx context.Context, id int64) error
}

type NotificationStationAnnouncementReq struct {
	ID            *int64
	Title         *string
	IsGlobal      *bool
	ScheduledFrom *time.Time
	ScheduledTo   *time.Time
	CreatedFrom   *time.Time
	CreatedTo     *time.Time
}

type NotificationStationAnnouncementPageResp struct {
	Rows []*model.NotificationStationAnnouncement
	Page *commonmodel.PageResp
}
