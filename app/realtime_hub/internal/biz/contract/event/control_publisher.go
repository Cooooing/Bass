package event

import "context"

type ControlPublisher interface {
	PublishCloseConnection(ctx context.Context, realm, nodeID, connectionID, reason string) error
}
