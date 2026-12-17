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

type EmailDeliveryService struct {
	v1.UnimplementedNotifyEmailDeliveryServiceServer
	timestampSupport
	usecase *usecase.EmailDeliveryUsecase
}

func NewEmailDeliveryService(deliveryUsecase *usecase.EmailDeliveryUsecase) *EmailDeliveryService {
	return &EmailDeliveryService{usecase: deliveryUsecase}
}

func (s *EmailDeliveryService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyEmailDeliveryServiceServer(gs, s)
}

func (*EmailDeliveryService) RegisterHTTP(*http.Server) {}

func (s *EmailDeliveryService) PageEmailDeliveries(ctx context.Context, req *v1.PageEmailDeliveries_Req) (*v1.PageEmailDeliveries_Resp, error) {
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
	result, err := s.usecase.Page(ctx, &usecase.PageEmailDeliveriesReq{
		Page: commonmodel.PageReqFromProto(req.GetPage()), ReceiverID: req.ReceiverId, EventID: req.EventId,
		BatchID: req.BatchId, NotificationType: notificationType, Status: status,
		CreatedAfter: createdAfter, CreatedBefore: createdBefore,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PageEmailDeliveries_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationEmailDelivery, _ int) *v1.PageEmailDeliveries_Resp_Row {
			return &v1.PageEmailDeliveries_Resp_Row{
				Id: row.ID, ReceiverId: lo.FromPtr(row.ReceiverID), ReceiverEmail: row.ToEmail,
				NotificationType: row.NotificationType.String(), EventId: row.EventID, BatchId: row.BatchID,
				Subject: row.Subject, Body: row.Body, ContentType: row.ContentType,
				Status:           notifyenum.NotificationChannelStatusMap.MustToProto(row.Status).String(),
				ProviderResponse: lo.FromPtr(row.ProviderResp), CreatedAt: s.timestamp(row.CreatedAt), SentAt: s.timestamp(row.SentAt),
			}
		}), Page: result.Page.ToProto(),
	}, nil
}
