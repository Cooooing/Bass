package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"
	"time"

	"user/internal/biz/model"
)

type RbacRoleRepo interface {
	Create(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error)
	Update(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error)
	DeleteByIDs(ctx context.Context, req *RbacRoleDeleteByIDsReq) error

	Get(ctx context.Context, req *RbacRoleReq) (*model.RbacRole, error)
	List(ctx context.Context, req *RbacRoleReq) ([]*model.RbacRole, error)
	Map(ctx context.Context, req *RbacRoleReq) (map[int64]*model.RbacRole, error)
	Page(ctx context.Context, req *RbacRoleReq, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error)
	Count(ctx context.Context, req *RbacRoleReq) (int, error)
	Exist(ctx context.Context, req *RbacRoleReq) (bool, error)

	ListUserIDsByRole(ctx context.Context, req *RbacRoleListUserIDsReq) ([]int64, error)
	ListPermissionIDsByRole(ctx context.Context, req *RbacRoleListPermissionIDsReq) ([]int64, error)
	ReplaceRolePermissions(ctx context.Context, req *RbacRoleReplacePermissionsReq) error
	GrantRole(ctx context.Context, req *RbacRoleGrantReq) error
	RevokeRole(ctx context.Context, req *RbacRoleRevokeReq) error
}

// RbacRoleReq 收敛角色实体的可组合筛选条件。
type RbacRoleReq struct {
	Realm   commonenum.LoginRealm
	IDs     []int64
	ID      *int64
	Name    *string
	UserID  *int64
	Keyword *string
}

// RbacRoleDeleteByIDsReq 描述同一登录域内待删除的角色。
type RbacRoleDeleteByIDsReq struct {
	Realm commonenum.LoginRealm
	IDs   []int64
}

// RbacRoleListUserIDsReq 描述按角色查询有效授权账号的条件。
type RbacRoleListUserIDsReq struct{ RoleID int64 }

// RbacRoleListPermissionIDsReq 描述按角色集合查询权限标识的条件。
type RbacRoleListPermissionIDsReq struct{ RoleIDs []int64 }

// RbacRoleReplacePermissionsReq 描述角色权限关系的整体替换。
type RbacRoleReplacePermissionsReq struct {
	RoleID        int64
	PermissionIDs []int64
}

// RbacRoleGrantReq 描述向账号授予角色的条件。
type RbacRoleGrantReq struct {
	UserID    int64
	RoleID    int64
	GrantedBy int64
	ExpiresAt *time.Time
}

// RbacRoleRevokeReq 描述撤销账号角色的条件。
type RbacRoleRevokeReq struct {
	UserID int64
	RoleID int64
}
