package usecase

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/repo"
)

type RbacAPIUsecase struct {
	repo repo.RbacAPIRepo
}

func NewRbacAPIUsecase(repo repo.RbacAPIRepo) *RbacAPIUsecase {
	return &RbacAPIUsecase{repo: repo}
}

type PageAPIsReq struct {
	Keyword               string
	AuthorizationRequired *bool
	Active                *bool
}

func (u *RbacAPIUsecase) PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *PageAPIsReq) (*model.RbacAPIPage, error) {
	return u.repo.PageAPIs(ctx, page, &repo.PageAPIsReq{Keyword: req.Keyword, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
}
