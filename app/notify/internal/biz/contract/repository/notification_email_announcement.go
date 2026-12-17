package repository

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"notify/internal/biz/model"
)

type NotificationEmailAnnouncementRepo interface {
	Get(ctx context.Context, req *NotificationEmailAnnouncementReq) (*model.NotificationEmailAnnouncement, error)
	List(ctx context.Context, req *NotificationEmailAnnouncementReq) ([]*model.NotificationEmailAnnouncement, error)
	Map(ctx context.Context, req *NotificationEmailAnnouncementReq) (map[int64]*model.NotificationEmailAnnouncement, error)
	Page(ctx context.Context, req *NotificationEmailAnnouncementReq, page *commonmodel.PageReq) (*NotificationEmailAnnouncementPageResp, error)
	Count(ctx context.Context, req *NotificationEmailAnnouncementReq) (int, error)
	Exist(ctx context.Context, req *NotificationEmailAnnouncementReq) (bool, error)
	Create(ctx context.Context, announcement *model.NotificationEmailAnnouncement) (*model.NotificationEmailAnnouncement, error)
	DeleteByID(ctx context.Context, id int64) error
}

type NotificationEmailAnnouncementReq struct {
	ID            *int64
	Subject       *string
	IsGlobal      *bool
	ScheduledFrom *time.Time
	ScheduledTo   *time.Time
	CreatedFrom   *time.Time
	CreatedTo     *time.Time
}

type NotificationEmailAnnouncementPageResp struct {
	Rows []*model.NotificationEmailAnnouncement
	Page *commonmodel.PageResp
}
