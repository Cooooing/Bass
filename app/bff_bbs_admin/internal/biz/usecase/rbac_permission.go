package usecase

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacPermissionUsecase struct {
	repo contractrpc.RbacPermissionRepo
}

type UpsertPermissionReq struct {
	ID          int64
	Realm       string
	Description *string
	Type        string
	ParentID    *int64
	Route       string
	Icon        *string
	Sort        int32
	Enabled     *bool
	APIIDs      []int64
	OperatorID  int64
}

type PagePermissionsReq struct {
	Realm   string
	Route   *string
	Type    *string
	Enabled *bool
}
type DeletePermissionReq struct {
	ID         int64
	Realm      string
	OperatorID int64
}

func NewRbacPermissionUsecase(repo contractrpc.RbacPermissionRepo) *RbacPermissionUsecase {
	return &RbacPermissionUsecase{repo: repo}
}

func (u *RbacPermissionUsecase) PagePermissions(ctx context.Context, page *commonmodel.PageReq, req *PagePermissionsReq) (*model.RbacPermissionPage, error) {
	return u.repo.PagePermissions(ctx, page, &contractrpc.PagePermissionsReq{Realm: req.Realm, Route: req.Route, Type: req.Type, Enabled: req.Enabled})
}

func (u *RbacPermissionUsecase) UpsertPermission(ctx context.Context, req *UpsertPermissionReq) (*model.RbacPermission, error) {
	return u.repo.UpsertPermission(ctx, &contractrpc.UpsertPermissionReq{ID: req.ID, Realm: req.Realm, Description: req.Description, Type: req.Type, ParentID: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: req.Enabled, APIIDs: req.APIIDs, OperatorID: req.OperatorID})
}

func (u *RbacPermissionUsecase) DeletePermission(ctx context.Context, req *DeletePermissionReq) error {
	return u.repo.DeletePermission(ctx, &contractrpc.DeletePermissionReq{ID: req.ID, Realm: req.Realm, OperatorID: req.OperatorID})
}
