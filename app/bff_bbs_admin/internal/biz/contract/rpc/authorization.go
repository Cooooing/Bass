package rpc

import "context"

type GetAuthorizationOperationReq struct {
	OperationCode string
}

type GetAuthorizationOperationResp struct {
	Exists                bool
	Active                bool
	AuthorizationRequired bool
}

type AuthorizationRepo interface {
	GetOperation(ctx context.Context, req *GetAuthorizationOperationReq) (*GetAuthorizationOperationResp, error)
}
