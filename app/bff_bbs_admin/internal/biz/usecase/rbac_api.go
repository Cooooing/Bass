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
	Realm                 string
	Name                  *string
	OperationCode         *string
	AuthorizationRequired *bool
	Active                *bool
}

type DeleteAPIsReq struct {
	Realm string
	IDs   []int64
}

func (u *RbacAPIUsecase) PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *PageAPIsReq) (*model.RbacAPIPage, error) {
	return u.repo.PageAPIs(ctx, page, &contractrpc.PageAPIsReq{Realm: req.Realm, Name: req.Name, OperationCode: req.OperationCode, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
}

func (u *RbacAPIUsecase) DeleteAPIs(ctx context.Context, req *DeleteAPIsReq) error {
	return u.repo.DeleteAPIs(ctx, &contractrpc.DeleteAPIsReq{Realm: req.Realm, IDs: req.IDs})
}
