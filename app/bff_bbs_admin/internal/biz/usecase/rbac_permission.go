package usecase

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/repo"
)

type RbacPermissionUsecase struct {
	repo repo.RbacPermissionRepo
}

type UpsertPermissionReq struct {
	ID         int64
	Code       string
	Name       string
	Type       string
	ParentID   *int64
	Route      *string
	Icon       *string
	Sort       int32
	Enabled    bool
	APIIDs     []int64
	OperatorID int64
}

type PagePermissionsReq struct {
	Keyword string
	Type    *string
}
type DeletePermissionReq struct {
	ID         int64
	OperatorID int64
}

func NewRbacPermissionUsecase(repo repo.RbacPermissionRepo) *RbacPermissionUsecase {
	return &RbacPermissionUsecase{repo: repo}
}

func (u *RbacPermissionUsecase) PagePermissions(ctx context.Context, page *commonmodel.PageReq, req *PagePermissionsReq) (*model.RbacPermissionPage, error) {
	return u.repo.PagePermissions(ctx, page, &repo.PagePermissionsReq{Keyword: req.Keyword, Type: req.Type})
}

func (u *RbacPermissionUsecase) UpsertPermission(ctx context.Context, req *UpsertPermissionReq) (*model.RbacPermission, error) {
	return u.repo.UpsertPermission(ctx, &repo.UpsertPermissionReq{ID: req.ID, Code: req.Code, Name: req.Name, Type: req.Type, ParentID: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: req.Enabled, APIIDs: req.APIIDs, OperatorID: req.OperatorID})
}

func (u *RbacPermissionUsecase) DeletePermission(ctx context.Context, req *DeletePermissionReq) error {
	return u.repo.DeletePermission(ctx, &repo.DeletePermissionReq{ID: req.ID, OperatorID: req.OperatorID})
}
