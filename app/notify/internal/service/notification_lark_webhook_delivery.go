package service

import (
	"context"
	"fmt"
	"time"

	commonmodel "common/pkg/model"
	v1 "common/proto/gen/notify/v1"

	"notify/internal/biz/model"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type LarkWebhookDeliveryService struct {
	v1.UnimplementedNotifyLarkWebhookDeliveryServiceServer
	timestampSupport
	usecase *usecase.LarkWebhookDeliveryUsecase
}

func NewLarkWebhookDeliveryService(deliveryUsecase *usecase.LarkWebhookDeliveryUsecase) *LarkWebhookDeliveryService {
	return &LarkWebhookDeliveryService{usecase: deliveryUsecase}
}

func (s *LarkWebhookDeliveryService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyLarkWebhookDeliveryServiceServer(gs, s)
}

func (*LarkWebhookDeliveryService) RegisterHTTP(*http.Server) {}

func (s *LarkWebhookDeliveryService) PageLarkWebhookDeliveries(ctx context.Context, req *v1.PageLarkWebhookDeliveries_Req) (*v1.PageLarkWebhookDeliveries_Resp, error) {
	var notificationType *notifyenum.NotificationType
	if req.NotificationType != nil {
		value := notifyenum.NotificationType(req.GetNotificationType())
		notificationType = &value
	}
	var status *notifyenum.NotificationChannelStatus
	if req.Status != nil {
		value := notifyenum.NotificationChannelStatus(req.GetStatus())
		if _, ok := notifyenum.NotificationChannelStatusMap.ToProto(value); !ok {
			return nil, fmt.Errorf("unknown notification status %q", value)
		}
		status = &value
	}
	var createdAfter, createdBefore *time.Time
	if req.GetCreatedAfter() != nil {
		value := req.GetCreatedAfter().AsTime()
		createdAfter = &value
	}
	if req.GetCreatedBefore() != nil {
		value := req.GetCreatedBefore().AsTime()
		createdBefore = &value
	}
	result, err := s.usecase.Page(ctx, &usecase.PageLarkWebhookDeliveriesReq{
		Page: commonmodel.PageReqFromProto(req.GetPage()), WebhookID: req.WebhookId, EventID: req.EventId,
		NotificationType: notificationType, Status: status, CreatedAfter: createdAfter, CreatedBefore: createdBefore,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PageLarkWebhookDeliveries_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationLarkWebhookDelivery, _ int) *v1.PageLarkWebhookDeliveries_Resp_Row {
			providerStatus := int32(0)
			if row.HTTPStatus != nil && *row.HTTPStatus >= 100 && *row.HTTPStatus <= 599 {
				providerStatus = int32(*row.HTTPStatus)
			}
			return &v1.PageLarkWebhookDeliveries_Resp_Row{
				Id: row.ID, WebhookId: row.WebhookID, NotificationType: row.NotificationType.String(), EventId: row.EventID,
				RequestBody: row.RequestBody, Status: notifyenum.NotificationChannelStatusMap.MustToProto(row.Status).String(),
				ProviderStatus: providerStatus, ProviderResponse: lo.FromPtr(row.RespBody),
				CreatedAt: s.timestamp(row.CreatedAt), SentAt: s.timestamp(row.SentAt),
			}
		}), Page: result.Page.ToProto(),
	}, nil
}
