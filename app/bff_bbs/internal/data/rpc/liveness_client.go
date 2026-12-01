package rpc

import (
	"common/pkg/client/rpc"
	userv1 "common/proto/gen/user/v1"
	"context"
	"fmt"
	"time"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ contractrpc.LivenessClient = (*LivenessClient)(nil)

type LivenessClient struct{ user *rpc.UserClient }

func NewLivenessClient(user *rpc.UserClient) contractrpc.LivenessClient {
	return &LivenessClient{user: user}
}
func (c *LivenessClient) Get(ctx context.Context, userID int64, date time.Time) (*contractrpc.Liveness, error) {
	res, err := c.user.Liveness.GetUserLiveness(ctx, &userv1.GetUserLiveness_Req{UserId: userID, Date: timestamppb.New(date)})
	if err != nil {
		return nil, err
	}
	return &contractrpc.Liveness{Score: res.GetScore(), MaxScore: res.GetMaxScore(), CheckinScore: res.GetCheckinScore(), Settled: res.GetSettled(), RewardStatus: res.GetRewardStatus()}, nil
}
func (c *LivenessClient) Claim(ctx context.Context, userID int64, date time.Time) (*contractrpc.Liveness, error) {
	res, err := c.user.Liveness.ClaimUserLivenessReward(ctx, &userv1.ClaimUserLivenessReward_Req{UserId: userID, Date: timestamppb.New(date)})
	if err != nil {
		return nil, err
	}
	points := res.GetRewardPoints()
	const minInt32, maxInt32 = int64(-1 << 31), int64(1<<31 - 1)
	if points < minInt32 || points > maxInt32 {
		return nil, fmt.Errorf("liveness reward points %d exceed int32 range", points)
	}
	return &contractrpc.Liveness{Score: int32(points), Settled: true, RewardStatus: res.GetRewardStatus()}, nil
}
