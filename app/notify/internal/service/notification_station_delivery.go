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

type StationDeliveryService struct {
	v1.UnimplementedNotifyStationDeliveryServiceServer
	timestampSupport
	usecase *usecase.StationDeliveryUsecase
}

func NewStationDeliveryService(deliveryUsecase *usecase.StationDeliveryUsecase) *StationDeliveryService {
	return &StationDeliveryService{usecase: deliveryUsecase}
}

func (s *StationDeliveryService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyStationDeliveryServiceServer(gs, s)
}

func (*StationDeliveryService) RegisterHTTP(*http.Server) {}

func (s *StationDeliveryService) PageStationDeliveries(ctx context.Context, req *v1.PageStationDeliveries_Req) (*v1.PageStationDeliveries_Resp, error) {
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
	result, err := s.usecase.Page(ctx, &usecase.PageStationDeliveriesReq{
		Page: commonmodel.PageReqFromProto(req.GetPage()), ReceiverID: req.ReceiverId, EventID: req.EventId,
		BatchID: req.BatchId, NotificationType: notificationType, Status: status,
		CreatedAfter: createdAfter, CreatedBefore: createdBefore,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PageStationDeliveries_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationStationMessage, _ int) *v1.PageStationDeliveries_Resp_Row {
			return &v1.PageStationDeliveries_Resp_Row{
				Id: row.ID, ReceiverId: row.ReceiverID, NotificationType: row.NotificationType.String(), EventId: row.EventID,
				Title: row.Title, Content: row.Content, Status: notifyenum.NotificationChannelStatusMap.MustToProto(row.Status).String(),
				ReadAt: s.timestamp(row.ReadAt), CreatedAt: s.timestamp(row.CreatedAt),
				BatchId: row.BatchID,
			}
		}), Page: result.Page.ToProto(),
	}, nil
}
