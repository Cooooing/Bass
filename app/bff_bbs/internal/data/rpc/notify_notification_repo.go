package rpc

import (
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	notifyv1 "common/proto/gen/notify/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.NotificationClient = (*NotificationClient)(nil)

type NotificationClient struct {
	notifyClient *rpc.NotifyClient
}

func NewNotificationClient(
	notifyClient *rpc.NotifyClient,
) contractrpc.NotificationClient {
	return &NotificationClient{
		notifyClient: notifyClient,
	}
}

func (r *NotificationClient) ListNotifications(ctx context.Context, req *contractrpc.ListNotificationsReq) (*contractrpc.ListNotificationsResp, error) {
	listReq := &notifyv1.ListStationMessages_Req{
		UserId: req.UserID,
	}
	if req.Page != nil {
		listReq.Page = (&commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}).ToProto()
	}
	reply, err := r.notifyClient.StationMessage.ListStationMessages(ctx, listReq)
	if err != nil {
		return nil, err
	}
	rows := make([]*contractrpc.Notification, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		row := &contractrpc.Notification{
			ID:               item.GetId(),
			EventID:          item.GetEventId(),
			ReceiverID:       item.GetReceiverId(),
			NotificationType: int32(item.GetNotificationType()),
			Title:            item.GetTitle(),
			Content:          item.GetContent(),
			CreatedAt:        new(item.GetCreatedAt().AsTime()),
			UpdatedAt:        new(item.GetUpdatedAt().AsTime()),
		}
		if item.GetReadAt() != nil {
			row.ReadAt = new(item.GetReadAt().AsTime())
		}
		rows = append(rows, row)
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	return &contractrpc.ListNotificationsResp{
		Page: page,
		Rows: rows,
	}, nil
}

func (r *NotificationClient) MarkReadNotification(ctx context.Context, req *contractrpc.MarkReadNotificationReq) (int32, error) {
	reply, err := r.notifyClient.StationMessage.MarkReadStationMessage(ctx, &notifyv1.MarkReadStationMessage_Req{
		UserId: req.UserID,
		Ids:    req.IDs,
	})
	if err != nil {
		return 0, err
	}
	return reply.GetCount(), nil
}

func (r *NotificationClient) CountUnreadNotifications(ctx context.Context, userID int64) (int64, error) {
	reply, err := r.notifyClient.StationMessage.CountUnreadStationMessages(ctx, &notifyv1.CountUnreadStationMessages_Req{
		UserId: userID,
	})
	if err != nil {
		return 0, err
	}
	return reply.GetCount(), nil
}
