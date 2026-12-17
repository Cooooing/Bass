package service

import (
	"context"

	"common/pkg/client/rpc"
	v1 "common/proto/gen/bff_bbs_admin/notification/v1"
	notifyv1 "common/proto/gen/notify/v1"

	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type NotificationStationAnnouncementAdminService struct {
	v1.UnimplementedNotificationStationAnnouncementAdminServiceServer
	*NotificationAdminSupport
	platformClient *rpc.PlatformClient
}

func NewNotificationStationAnnouncementAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase, platformClient *rpc.PlatformClient) *NotificationStationAnnouncementAdminService {
	return &NotificationStationAnnouncementAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase), platformClient: platformClient}
}

func (s *NotificationStationAnnouncementAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationStationAnnouncementAdminServiceServer(gs, s)
}

func (s *NotificationStationAnnouncementAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationStationAnnouncementAdminServiceHTTPServer(hs, s)
}

func (s *NotificationStationAnnouncementAdminService) PageStationAnnouncements(ctx context.Context, req *v1.PageStationAnnouncements_Req) (*v1.PageStationAnnouncements_Resp, error) {
	internalReq := &notifyv1.PageStationAnnouncements_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.StationAnnouncement.PageStationAnnouncements(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageStationAnnouncements_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	ids := lo.FlatMap(resp.GetRows(), func(row *v1.StationAnnouncementRow, _ int) []int64 {
		return append([]int64{row.GetCreatedById()}, row.GetUserIds()...)
	})
	names, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	avatarURLs, err := s.accountAvatarURLs(ctx, s.platformClient, names)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.StationAnnouncementRow, _ int) {
		if account := names[row.GetCreatedById()]; account != nil {
			row.CreatedByName = account.Name
		}
		row.Recipients = lo.Map(row.GetUserIds(), func(id int64, _ int) *v1.StationAnnouncementRecipient {
			account := names[id]
			recipient := &v1.StationAnnouncementRecipient{Id: id}
			if account != nil {
				recipient.Name = account.Name
			}
			if account != nil && account.Nickname != nil {
				recipient.Nickname = *account.Nickname
			}
			if account != nil && account.AvatarAssetID != nil {
				recipient.AvatarUrl = avatarURLs[*account.AvatarAssetID]
			}
			return recipient
		})
	})
	return resp, nil
}

func (s *NotificationStationAnnouncementAdminService) CreateStationAnnouncement(ctx context.Context, req *v1.CreateStationAnnouncement_Req) (*v1.CreateStationAnnouncement_Resp, error) {
	operatorID, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq := &notifyv1.CreateStationAnnouncement_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	internalReq.OperatorId = operatorID
	result, err := s.notifyClient.StationAnnouncement.CreateStationAnnouncement(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.CreateStationAnnouncement_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	if resp.GetRow() != nil {
		if account, err := s.accountNames(ctx, []int64{resp.GetRow().GetCreatedById()}); err == nil {
			if item := account[resp.GetRow().GetCreatedById()]; item != nil {
				resp.Row.CreatedByName = item.Name
			}
		}
	}
	return resp, nil
}
