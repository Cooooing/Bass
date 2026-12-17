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

type NotificationStationDeliveryAdminService struct {
	v1.UnimplementedNotificationStationDeliveryAdminServiceServer
	*NotificationAdminSupport
}

func NewNotificationStationDeliveryAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationStationDeliveryAdminService {
	return &NotificationStationDeliveryAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationStationDeliveryAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationStationDeliveryAdminServiceServer(gs, s)
}

func (s *NotificationStationDeliveryAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationStationDeliveryAdminServiceHTTPServer(hs, s)
}

func (s *NotificationStationDeliveryAdminService) PageStationDeliveries(ctx context.Context, req *v1.PageStationDeliveries_Req) (*v1.PageStationDeliveries_Resp, error) {
	internalReq := &notifyv1.PageStationDeliveries_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.StationDelivery.PageStationDeliveries(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageStationDeliveries_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	accounts, err := s.accountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageStationDeliveries_Resp_StationDeliveryRow, _ int) int64 { return row.GetReceiverId() }))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageStationDeliveries_Resp_StationDeliveryRow, _ int) {
		if account := accounts[row.GetReceiverId()]; account != nil {
			row.ReceiverName = account.Name
		}
	})
	return resp, nil
}
