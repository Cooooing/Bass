package rpc

import (
	"context"

	"bff_bbs_admin/internal/biz/model"
)

type RbacAuthorizationRepo interface {
	GetPrincipal(ctx context.Context, req *GetPrincipalReq) (*model.RbacPrincipal, error)
}

type GetPrincipalReq struct {
	UserID int64
	IsRoot bool
}
