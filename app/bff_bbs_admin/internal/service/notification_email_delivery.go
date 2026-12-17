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

type NotificationEmailDeliveryAdminService struct {
	v1.UnimplementedNotificationEmailDeliveryAdminServiceServer
	*NotificationAdminSupport
}

func NewNotificationEmailDeliveryAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationEmailDeliveryAdminService {
	return &NotificationEmailDeliveryAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationEmailDeliveryAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationEmailDeliveryAdminServiceServer(gs, s)
}

func (s *NotificationEmailDeliveryAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationEmailDeliveryAdminServiceHTTPServer(hs, s)
}

func (s *NotificationEmailDeliveryAdminService) PageEmailDeliveries(ctx context.Context, req *v1.PageEmailDeliveries_Req) (*v1.PageEmailDeliveries_Resp, error) {
	internalReq := &notifyv1.PageEmailDeliveries_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.EmailDelivery.PageEmailDeliveries(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageEmailDeliveries_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	accounts, err := s.accountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageEmailDeliveries_Resp_EmailDeliveryRow, _ int) int64 { return row.GetReceiverId() }))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageEmailDeliveries_Resp_EmailDeliveryRow, _ int) {
		if account := accounts[row.GetReceiverId()]; account != nil {
			row.ReceiverName = account.Name
			if row.GetReceiverEmail() == "" {
				row.ReceiverEmail = lo.FromPtr(account.Email)
			}
		}
	})
	return resp, nil
}
