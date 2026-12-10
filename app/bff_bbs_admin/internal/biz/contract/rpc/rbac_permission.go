package rpc

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacPermissionRepo interface {
	PagePermissions(ctx context.Context, page *commonmodel.PageReq, req *PagePermissionsReq) (*model.RbacPermissionPage, error)
	UpsertPermission(ctx context.Context, req *UpsertPermissionReq) (*model.RbacPermission, error)
	DeletePermission(ctx context.Context, req *DeletePermissionReq) error
}

type PagePermissionsReq struct {
	Realm   string
	Route   *string
	Type    *string
	Enabled *bool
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

type DeletePermissionReq struct {
	ID         int64
	Realm      string
	OperatorID int64
}
