package rpc

import (
	commonrpc "common/pkg/client/rpc"
	userv1 "common/proto/gen/user/v1"
)

func ProvideUserAuthClient(userClient *commonrpc.UserClient) userv1.AuthServiceClient {
	return userClient.Auth
}
