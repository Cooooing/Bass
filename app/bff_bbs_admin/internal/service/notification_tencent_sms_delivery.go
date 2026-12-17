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

type NotificationTencentSMSDeliveryAdminService struct {
	v1.UnimplementedNotificationTencentSMSDeliveryAdminServiceServer
	*NotificationAdminSupport
}

func NewNotificationTencentSMSDeliveryAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationTencentSMSDeliveryAdminService {
	return &NotificationTencentSMSDeliveryAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationTencentSMSDeliveryAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationTencentSMSDeliveryAdminServiceServer(gs, s)
}

func (s *NotificationTencentSMSDeliveryAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationTencentSMSDeliveryAdminServiceHTTPServer(hs, s)
}

func (s *NotificationTencentSMSDeliveryAdminService) PageTencentSMSDeliveries(ctx context.Context, req *v1.PageTencentSMSDeliveries_Req) (*v1.PageTencentSMSDeliveries_Resp, error) {
	internalReq := &notifyv1.PageTencentSMSDeliveries_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.TencentSMSDelivery.PageTencentSMSDeliveries(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageTencentSMSDeliveries_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	accounts, err := s.accountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageTencentSMSDeliveries_Resp_TencentSMSDeliveryRow, _ int) int64 {
		return row.GetReceiverId()
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageTencentSMSDeliveries_Resp_TencentSMSDeliveryRow, _ int) {
		if account := accounts[row.GetReceiverId()]; account != nil {
			row.ReceiverName = account.Name
			if row.GetReceiverPhone() == "" {
				row.ReceiverPhone = lo.FromPtr(account.Phone)
			}
		}
	})
	return resp, nil
}
