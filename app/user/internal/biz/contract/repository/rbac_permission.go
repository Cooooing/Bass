package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
	"user/internal/enum"
)

type RbacPermissionRepo interface {
	GetPermission(ctx context.Context, realm commonenum.LoginRealm, permissionID int64) (*model.RbacPermission, error)
	ListPermissions(ctx context.Context, realm commonenum.LoginRealm) ([]*model.RbacPermission, error)
	PagePermissions(ctx context.Context, realm commonenum.LoginRealm, page *commonmodel.PageReq, keyword string, permissionType *enum.RbacPermissionType) ([]*model.RbacPermission, *commonmodel.PageResp, error)
	SavePermission(ctx context.Context, row *model.RbacPermission) (*model.RbacPermission, error)
	DeletePermission(ctx context.Context, realm commonenum.LoginRealm, permissionID int64) error
	ListAPIIDsByPermissions(ctx context.Context, permissionIDs []int64) ([]int64, error)
	ReplacePermissionAPIs(ctx context.Context, permissionID int64, apiIDs []int64) error
}
