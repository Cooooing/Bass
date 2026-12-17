//nolint:dupl // This adapter mirrors the separately typed station announcement service.
package service

import (
	"context"
	"time"

	commonmodel "common/pkg/model"
	v1 "common/proto/gen/notify/v1"

	"notify/internal/biz/model"
	"notify/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type EmailAnnouncementService struct {
	v1.UnimplementedNotifyEmailAnnouncementServiceServer
	timestampSupport
	announcementUsecase *usecase.EmailAnnouncementUsecase
}

func NewEmailAnnouncementService(announcementUsecase *usecase.EmailAnnouncementUsecase) *EmailAnnouncementService {
	return &EmailAnnouncementService{announcementUsecase: announcementUsecase}
}

func (s *EmailAnnouncementService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyEmailAnnouncementServiceServer(gs, s)
}

func (*EmailAnnouncementService) RegisterHTTP(*http.Server) {}

func (s *EmailAnnouncementService) PageEmailAnnouncements(ctx context.Context, req *v1.PageEmailAnnouncements_Req) (*v1.PageEmailAnnouncements_Resp, error) {
	var query *usecase.PageEmailAnnouncementsQuery
	if req.GetQuery() != nil {
		query = &usecase.PageEmailAnnouncementsQuery{Subject: req.GetQuery().Subject, IsGlobal: req.GetQuery().IsGlobal}
		if value := req.GetQuery().GetScheduledAtRange(); value != nil {
			if value.GetStart() != nil {
				start := value.GetStart().AsTime()
				query.ScheduledFrom = &start
			}
			if value.GetEnd() != nil {
				end := value.GetEnd().AsTime()
				query.ScheduledTo = &end
			}
		}
		if value := req.GetQuery().GetCreatedAtRange(); value != nil {
			if value.GetStart() != nil {
				start := value.GetStart().AsTime()
				query.CreatedFrom = &start
			}
			if value.GetEnd() != nil {
				end := value.GetEnd().AsTime()
				query.CreatedTo = &end
			}
		}
	}
	result, err := s.announcementUsecase.Page(ctx, &usecase.PageEmailAnnouncementsReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Query: query})
	if err != nil {
		return nil, err
	}
	return &v1.PageEmailAnnouncements_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationEmailAnnouncement, _ int) *v1.PageEmailAnnouncements_Resp_Row {
			return &v1.PageEmailAnnouncements_Resp_Row{Id: row.ID, IsGlobal: row.IsGlobal, UserIds: row.UserIDs,
				Subject: row.Subject, HtmlBody: row.HTMLBody, ScheduledAt: s.timestamp(row.ScheduledAt), CreatedById: row.CreatedByID, CreatedAt: s.timestamp(&row.CreatedAt)}
		}),
		Page: result.Page.ToProto(),
	}, nil
}

func (s *EmailAnnouncementService) CreateEmailAnnouncement(ctx context.Context, req *v1.CreateEmailAnnouncement_Req) (*v1.CreateEmailAnnouncement_Resp, error) {
	var scheduledAt *time.Time
	if req.GetScheduledAt() != nil {
		value := req.GetScheduledAt().AsTime()
		scheduledAt = &value
	}
	row, err := s.announcementUsecase.Create(ctx, &usecase.CreateEmailAnnouncementReq{
		IsGlobal: req.GetIsGlobal(), UserIDs: req.GetUserIds(), Subject: req.GetSubject(), HTMLBody: req.GetHtmlBody(),
		ScheduledAt: scheduledAt, OperatorID: req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateEmailAnnouncement_Resp{Row: &v1.PageEmailAnnouncements_Resp_Row{
		Id: row.ID, IsGlobal: row.IsGlobal, UserIds: row.UserIDs, Subject: row.Subject, HtmlBody: row.HTMLBody,
		ScheduledAt: s.timestamp(row.ScheduledAt), CreatedById: row.CreatedByID, CreatedAt: s.timestamp(&row.CreatedAt),
	}}, nil
}

func (s *EmailAnnouncementService) DeliverEmailAnnouncement(ctx context.Context, req *v1.DeliverEmailAnnouncement_Req) (*v1.DeliverEmailAnnouncement_Resp, error) {
	_, err := s.announcementUsecase.Deliver(ctx, &usecase.DeliverEmailAnnouncementReq{ID: req.GetEmailAnnouncementId()})
	if err != nil {
		return nil, err
	}
	return &v1.DeliverEmailAnnouncement_Resp{}, nil
}
