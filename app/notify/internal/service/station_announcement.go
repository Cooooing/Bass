//nolint:dupl // Separate gRPC contracts intentionally mirror email announcement adapter.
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

type StationAnnouncementService struct {
	v1.UnimplementedNotifyStationAnnouncementServiceServer
	timestampSupport
	announcementUsecase *usecase.StationAnnouncementUsecase
}

func NewStationAnnouncementService(announcementUsecase *usecase.StationAnnouncementUsecase) *StationAnnouncementService {
	return &StationAnnouncementService{announcementUsecase: announcementUsecase}
}

func (s *StationAnnouncementService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyStationAnnouncementServiceServer(gs, s)
}

func (*StationAnnouncementService) RegisterHTTP(*http.Server) {}

func (s *StationAnnouncementService) PageStationAnnouncements(ctx context.Context, req *v1.PageStationAnnouncements_Req) (*v1.PageStationAnnouncements_Resp, error) {
	var query *usecase.PageStationAnnouncementsQuery
	if req.GetQuery() != nil {
		query = &usecase.PageStationAnnouncementsQuery{
			Title: req.GetQuery().Title, IsGlobal: req.GetQuery().IsGlobal,
		}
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
	result, err := s.announcementUsecase.Page(ctx, &usecase.PageStationAnnouncementsReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Query: query})
	if err != nil {
		return nil, err
	}
	return &v1.PageStationAnnouncements_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationStationAnnouncement, _ int) *v1.PageStationAnnouncements_Resp_Row {
			return &v1.PageStationAnnouncements_Resp_Row{
				Id: row.ID, IsGlobal: row.IsGlobal, UserIds: row.UserIDs, Title: row.Title, Content: row.Content,
				ScheduledAt: s.timestamp(row.ScheduledAt), CreatedById: row.CreatedByID,
				CreatedAt: s.timestamp(&row.CreatedAt),
			}
		}),
		Page: result.Page.ToProto(),
	}, nil
}

func (s *StationAnnouncementService) CreateStationAnnouncement(ctx context.Context, req *v1.CreateStationAnnouncement_Req) (*v1.CreateStationAnnouncement_Resp, error) {
	var scheduledAt *time.Time
	if req.GetScheduledAt() != nil {
		value := req.GetScheduledAt().AsTime()
		scheduledAt = &value
	}
	row, err := s.announcementUsecase.Create(ctx, &usecase.CreateStationAnnouncementReq{
		IsGlobal: req.GetIsGlobal(), UserIDs: req.GetUserIds(), Title: req.GetTitle(), Content: req.GetContent(),
		ScheduledAt: scheduledAt, OperatorID: req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateStationAnnouncement_Resp{Row: &v1.PageStationAnnouncements_Resp_Row{
		Id: row.ID, IsGlobal: row.IsGlobal, UserIds: row.UserIDs, Title: row.Title, Content: row.Content,
		ScheduledAt: s.timestamp(row.ScheduledAt), CreatedById: row.CreatedByID,
		CreatedAt: s.timestamp(&row.CreatedAt),
	}}, nil
}

func (s *StationAnnouncementService) DeliverStationAnnouncement(ctx context.Context, req *v1.DeliverStationAnnouncement_Req) (*v1.DeliverStationAnnouncement_Resp, error) {
	_, err := s.announcementUsecase.Deliver(ctx, &usecase.DeliverStationAnnouncementReq{ID: req.GetStationAnnouncementId()})
	if err != nil {
		return nil, err
	}
	return &v1.DeliverStationAnnouncement_Resp{}, nil
}
