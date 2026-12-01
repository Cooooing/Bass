package usecase

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacAPIUsecase struct {
	repo contractrpc.RbacAPIRepo
}

func NewRbacAPIUsecase(repo contractrpc.RbacAPIRepo) *RbacAPIUsecase {
	return &RbacAPIUsecase{repo: repo}
}

type PageAPIsReq struct {
	Keyword               string
	AuthorizationRequired *bool
	Active                *bool
}

func (u *RbacAPIUsecase) PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *PageAPIsReq) (*model.RbacAPIPage, error) {
	return u.repo.PageAPIs(ctx, page, &contractrpc.PageAPIsReq{Keyword: req.Keyword, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
}
