package usecase

import (
	"context"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/repo"
)

type RbacAuthorizationUsecase struct {
	repo repo.RbacAuthorizationRepo
}

func NewRbacAuthorizationUsecase(repo repo.RbacAuthorizationRepo) *RbacAuthorizationUsecase {
	return &RbacAuthorizationUsecase{repo: repo}
}

type GetPrincipalReq struct{ UserID int64 }

func (u *RbacAuthorizationUsecase) GetPrincipal(ctx context.Context, req *GetPrincipalReq) (*model.RbacPrincipal, error) {
	return u.repo.GetPrincipal(ctx, &repo.GetPrincipalReq{UserID: req.UserID})
}
