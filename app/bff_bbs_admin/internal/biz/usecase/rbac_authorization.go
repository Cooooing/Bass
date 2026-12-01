package usecase

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"bff_bbs_admin/internal/biz/model"
)

type RbacAuthorizationUsecase struct {
	repo contractrpc.RbacAuthorizationRepo
}

func NewRbacAuthorizationUsecase(repo contractrpc.RbacAuthorizationRepo) *RbacAuthorizationUsecase {
	return &RbacAuthorizationUsecase{repo: repo}
}

type GetPrincipalReq struct{ UserID int64 }

func (u *RbacAuthorizationUsecase) GetPrincipal(ctx context.Context, req *GetPrincipalReq) (*model.RbacPrincipal, error) {
	return u.repo.GetPrincipal(ctx, &contractrpc.GetPrincipalReq{UserID: req.UserID})
}
