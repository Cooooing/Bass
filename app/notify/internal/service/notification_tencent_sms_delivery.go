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

type TencentSMSDeliveryService struct {
	v1.UnimplementedNotifyTencentSMSDeliveryServiceServer
	timestampSupport
	usecase *usecase.TencentSMSDeliveryUsecase
}

func NewTencentSMSDeliveryService(deliveryUsecase *usecase.TencentSMSDeliveryUsecase) *TencentSMSDeliveryService {
	return &TencentSMSDeliveryService{usecase: deliveryUsecase}
}

func (s *TencentSMSDeliveryService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyTencentSMSDeliveryServiceServer(gs, s)
}

func (*TencentSMSDeliveryService) RegisterHTTP(*http.Server) {}

func (s *TencentSMSDeliveryService) PageTencentSMSDeliveries(ctx context.Context, req *v1.PageTencentSMSDeliveries_Req) (*v1.PageTencentSMSDeliveries_Resp, error) {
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
	result, err := s.usecase.Page(ctx, &usecase.PageTencentSMSDeliveriesReq{
		Page: commonmodel.PageReqFromProto(req.GetPage()), ReceiverID: req.ReceiverId, Phone: req.Phone,
		EventID: req.EventId, NotificationType: notificationType, Status: status,
		CreatedAfter: createdAfter, CreatedBefore: createdBefore,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PageTencentSMSDeliveries_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationTencentSMSDelivery, _ int) *v1.PageTencentSMSDeliveries_Resp_Row {
			return &v1.PageTencentSMSDeliveries_Resp_Row{
				Id: row.ID, ReceiverId: lo.FromPtr(row.ReceiverID), ReceiverPhone: row.Phone,
				NotificationType: row.NotificationType.String(), EventId: row.EventID, SignName: row.SignName,
				TemplateParams: row.TemplateParams, Status: notifyenum.NotificationChannelStatusMap.MustToProto(row.Status).String(),
				ProviderResponse: lo.FromPtr(row.ProviderCode) + " " + lo.FromPtr(row.ProviderMessage),
				CreatedAt:        s.timestamp(row.CreatedAt), SentAt: s.timestamp(row.SentAt),
			}
		}), Page: result.Page.ToProto(),
	}, nil
}
