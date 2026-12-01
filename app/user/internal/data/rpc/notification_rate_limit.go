package rpc

import (
	"common/pkg/client/rpc"
	notifyv1enum "common/proto/gen/notify/enum/v1"
	notifyv1 "common/proto/gen/notify/v1"
	"context"

	contractrpc "user/internal/biz/contract/rpc"
)

var _ contractrpc.NotificationRateLimitClient = (*NotificationRateLimitClient)(nil)

type NotificationRateLimitClient struct {
	notifyClient *rpc.NotifyClient
}

func NewNotificationRateLimitClient(
	notifyClient *rpc.NotifyClient,
) contractrpc.NotificationRateLimitClient {
	return &NotificationRateLimitClient{
		notifyClient: notifyClient,
	}
}

func (c *NotificationRateLimitClient) CheckEmail(ctx context.Context, email string) (*contractrpc.NotificationRateLimitState, error) {
	reply, err := c.notifyClient.RateLimit.CheckNotificationRateLimit(ctx, &notifyv1.CheckNotificationRateLimit_Req{
		Channel:   notifyv1enum.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL,
		Recipient: email,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.NotificationRateLimitState{
		Limited:           reply.GetLimited(),
		RetryAfterSeconds: reply.GetRetryAfterSeconds(),
	}, nil
}

func (c *NotificationRateLimitClient) CheckPhone(ctx context.Context, phone string) (*contractrpc.NotificationRateLimitState, error) {
	reply, err := c.notifyClient.RateLimit.CheckNotificationRateLimit(ctx, &notifyv1.CheckNotificationRateLimit_Req{
		Channel:   notifyv1enum.NotificationChannel_NOTIFICATION_CHANNEL_TENCENT_SMS,
		Recipient: phone,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.NotificationRateLimitState{
		Limited:           reply.GetLimited(),
		RetryAfterSeconds: reply.GetRetryAfterSeconds(),
	}, nil
}
