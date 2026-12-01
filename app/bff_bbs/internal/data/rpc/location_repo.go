package rpc

import (
	"common/pkg/client/rpc"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.LocationClient = (*LocationClient)(nil)

type LocationClient struct {
	userClient *rpc.UserClient
}

func NewLocationClient(
	userClient *rpc.UserClient,
) contractrpc.LocationClient {
	return &LocationClient{
		userClient: userClient,
	}
}

func (r *LocationClient) GetCurrentLocation(ctx context.Context, userID int64) (*contractrpc.Location, error) {
	reply, err := r.userClient.Location.GetLocation(ctx, &userv1.GetLocation_Req{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	location := reply.GetLocation()
	var out *contractrpc.Location
	if location != nil {
		out = &contractrpc.Location{
			UserID:   location.GetUserId(),
			Country:  location.Country,
			Province: location.Province,
			City:     location.City,
		}
	}
	return out, nil
}
