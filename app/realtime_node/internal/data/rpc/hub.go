package rpc

import (
	"context"

	contractrpc "realtime_node/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	realtimehubv1 "common/proto/gen/realtime_hub/v1"
)

type HubClient struct {
	client realtimehubv1.RealtimeHubServiceClient
}

func NewHubClient(client *rpc.RealtimeHubClient) contractrpc.Hub {
	return &HubClient{client: client.Hub}
}

func (c *HubClient) Connect(ctx context.Context) (realtimehubv1.RealtimeHubService_ConnectClient, error) {
	return c.client.Connect(ctx)
}

func (c *HubClient) ConsumeTicket(ctx context.Context, realm, ticket string) (int64, error) {
	response, err := c.client.ConsumeRealtimeTicket(ctx, &realtimehubv1.ConsumeRealtimeTicket_Req{Realm: realm, Ticket: ticket})
	if err != nil {
		return 0, err
	}
	return response.GetUserId(), nil
}
