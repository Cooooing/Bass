package repository

import (
	"context"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"

	"user/internal/biz/model"
	"user/internal/enum"
)

type RbacPermissionRepo interface {
	Create(ctx context.Context, row *model.RbacPermission) (*model.RbacPermission, error)
	Update(ctx context.Context, row *model.RbacPermission) (*model.RbacPermission, error)
	DeleteByIDs(ctx context.Context, req *RbacPermissionDeleteByIDsReq) error

	Get(ctx context.Context, req *RbacPermissionReq) (*model.RbacPermission, error)
	List(ctx context.Context, req *RbacPermissionReq) ([]*model.RbacPermission, error)
	Map(ctx context.Context, req *RbacPermissionReq) (map[int64]*model.RbacPermission, error)
	Page(ctx context.Context, req *RbacPermissionReq, page *commonmodel.PageReq) ([]*model.RbacPermission, *commonmodel.PageResp, error)
	Count(ctx context.Context, req *RbacPermissionReq) (int, error)
	Exist(ctx context.Context, req *RbacPermissionReq) (bool, error)

	ListAPIIDsByPermissions(ctx context.Context, req *RbacPermissionListAPIIDsReq) ([]int64, error)
	ReplacePermissionAPIs(ctx context.Context, req *RbacPermissionReplaceAPIsReq) error
}

// RbacPermissionReq 收敛权限实体的可组合筛选条件。
type RbacPermissionReq struct {
	Realm          commonenum.LoginRealm
	IDs            []int64
	ID             *int64
	Keyword        *string
	PermissionType *enum.RbacPermissionType
}

// RbacPermissionDeleteByIDsReq 描述同一登录域内待删除的权限标识。
type RbacPermissionDeleteByIDsReq struct {
	Realm commonenum.LoginRealm
	IDs   []int64
}

// RbacPermissionListAPIIDsReq 描述按权限集合查询关联接口标识的条件。
type RbacPermissionListAPIIDsReq struct{ PermissionIDs []int64 }

// RbacPermissionReplaceAPIsReq 描述权限关联接口的整体替换条件。
type RbacPermissionReplaceAPIsReq struct {
	PermissionID int64
	APIIDs       []int64
}
