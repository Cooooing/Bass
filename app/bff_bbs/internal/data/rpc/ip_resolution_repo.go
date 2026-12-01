package rpc

import (
	"common/pkg/client/rpc"
	platformv1 "common/proto/gen/platform/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
)

var _ contractrpc.IPResolutionClient = (*IPResolutionClient)(nil)

type IPResolutionClient struct {
	platformClient *rpc.PlatformClient
}

func NewIPResolutionClient(platformClient *rpc.PlatformClient) contractrpc.IPResolutionClient {
	return &IPResolutionClient{platformClient: platformClient}
}

func (r *IPResolutionClient) Resolve(ctx context.Context, ip string) (*model.IpInfo, error) {
	resp, err := r.platformClient.IPResolution.ResolveIP(ctx, &platformv1.ResolveIP_Req{Ip: ip})
	if err != nil {
		return nil, err
	}
	return &model.IpInfo{
		Ip:          ip,
		Country:     resp.GetCountry(),
		Province:    resp.GetProvince(),
		City:        resp.GetCity(),
		ISP:         resp.GetIsp(),
		CountryCode: resp.GetCountryCode(),
	}, nil
}
