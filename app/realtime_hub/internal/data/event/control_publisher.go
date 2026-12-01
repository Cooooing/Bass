package event

import (
	"context"
	"fmt"

	contractevent "realtime_hub/internal/biz/contract/event"

	nats "common/pkg/client/nats"
	realtimehubv1 "common/proto/gen/realtime_hub/v1"

	"google.golang.org/protobuf/encoding/protojson"
)

type ControlPublisher struct {
	nats *nats.Client
}

func NewControlPublisher(nats *nats.Client) contractevent.ControlPublisher {
	return &ControlPublisher{nats: nats}
}

func (p *ControlPublisher) PublishCloseConnection(ctx context.Context, realm, nodeID, connectionID, reason string) error {
	payload, err := protojson.Marshal(&realtimehubv1.HubControl{
		Realm:  realm,
		NodeId: nodeID,
		Control: &realtimehubv1.Control{
			Payload: &realtimehubv1.Control_CloseConnection{
				CloseConnection: &realtimehubv1.CloseConnection{ConnectionId: connectionID, Reason: reason},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("encode realtime control: %w", err)
	}
	return p.nats.Publish(ctx, "realtime.control."+realm+"."+nodeID, &nats.Message{Data: payload})
}
