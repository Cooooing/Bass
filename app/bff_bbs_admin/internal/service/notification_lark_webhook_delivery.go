package service

import (
	"context"

	"common/pkg/client/rpc"
	v1 "common/proto/gen/bff_bbs_admin/notification/v1"
	notifyv1 "common/proto/gen/notify/v1"

	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

type NotificationLarkWebhookDeliveryAdminService struct {
	v1.UnimplementedNotificationLarkWebhookDeliveryAdminServiceServer
	*NotificationAdminSupport
}

func NewNotificationLarkWebhookDeliveryAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationLarkWebhookDeliveryAdminService {
	return &NotificationLarkWebhookDeliveryAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationLarkWebhookDeliveryAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationLarkWebhookDeliveryAdminServiceServer(gs, s)
}

func (s *NotificationLarkWebhookDeliveryAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationLarkWebhookDeliveryAdminServiceHTTPServer(hs, s)
}

func (s *NotificationLarkWebhookDeliveryAdminService) PageLarkWebhookDeliveries(ctx context.Context, req *v1.PageLarkWebhookDeliveries_Req) (*v1.PageLarkWebhookDeliveries_Resp, error) {
	internalReq := &notifyv1.PageLarkWebhookDeliveries_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.LarkWebhookDelivery.PageLarkWebhookDeliveries(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageLarkWebhookDeliveries_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
