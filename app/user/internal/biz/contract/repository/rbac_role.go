package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"
	"time"

	"user/internal/biz/model"
)

type RbacRoleRepo interface {
	Create(ctx context.Context, req *RbacRoleCreateReq) (*model.RbacRole, error)
	Update(ctx context.Context, req *RbacRoleUpdateReq) (*model.RbacRole, error)
	DeleteByIDs(ctx context.Context, req *RbacRoleDeleteByIDsReq) error

	Get(ctx context.Context, req *RbacRoleReq) (*model.RbacRole, error)
	List(ctx context.Context, req *RbacRoleReq) ([]*model.RbacRole, error)
	Map(ctx context.Context, req *RbacRoleReq) (map[int64]*model.RbacRole, error)
	Page(ctx context.Context, req *RbacRoleReq, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error)
	Count(ctx context.Context, req *RbacRoleReq) (int, error)
	Exist(ctx context.Context, req *RbacRoleReq) (bool, error)

	ListUserIDsByRole(ctx context.Context, req *RbacRoleListUserIDsReq) ([]int64, error)
	NearestUserRoleExpiry(ctx context.Context, req *RbacRoleNearestUserRoleExpiryReq) (*time.Time, error)
	ListPermissionIDsByRole(ctx context.Context, req *RbacRoleListPermissionIDsReq) ([]int64, error)
	MapPermissionIDsByRole(ctx context.Context, req *RbacRoleMapPermissionIDsReq) (map[int64][]int64, error)
	PageUserRoles(ctx context.Context, req *RbacRolePageUserRolesReq, page *commonmodel.PageReq) ([]*model.RbacUserRole, *commonmodel.PageResp, error)
	ReplaceRolePermissions(ctx context.Context, req *RbacRoleReplacePermissionsReq) error
	ReplaceUserRoles(ctx context.Context, req *RbacRoleReplaceUserRolesReq) error
	GrantRole(ctx context.Context, req *RbacRoleGrantReq) error
	RevokeRole(ctx context.Context, req *RbacRoleRevokeReq) error
}

// RbacRoleReq 收敛角色实体的可组合筛选条件。
type RbacRoleReq struct {
	Realm   commonenum.LoginRealm
	IDs     []int64
	ID      *int64
	Name    *string
	Enabled *bool
	UserID  *int64
}

// RbacRoleDeleteByIDsReq 描述同一登录域内待删除的角色。
type RbacRoleDeleteByIDsReq struct {
	Realm commonenum.LoginRealm
	IDs   []int64
}

// RbacRoleCreateReq 描述创建角色所需字段。
type RbacRoleCreateReq struct {
	Realm       commonenum.LoginRealm
	Name        string
	Description string
	Enabled     bool
	CreatedBy   *int64
	UpdatedBy   *int64
}

// RbacRoleUpdateReq 描述修改角色所需字段。
type RbacRoleUpdateReq struct {
	ID          int64
	Realm       commonenum.LoginRealm
	Name        string
	Description string
	Enabled     *bool
	UpdatedBy   int64
}

// RbacRoleListUserIDsReq 描述按角色查询有效授权账号的条件。
type RbacRoleListUserIDsReq struct{ RoleID int64 }

// RbacRoleNearestUserRoleExpiryReq 描述账号最近的角色授权过期时间查询。
type RbacRoleNearestUserRoleExpiryReq struct {
	Realm    commonenum.LoginRealm
	UserID   int64
	RoleName *string
	Enabled  *bool
}

// RbacRoleListPermissionIDsReq 描述按角色集合查询权限标识的条件。
type RbacRoleListPermissionIDsReq struct {
	Realm   commonenum.LoginRealm
	RoleIDs []int64
}

// RbacRoleMapPermissionIDsReq 描述按角色集合映射权限标识的条件。
type RbacRoleMapPermissionIDsReq struct {
	Realm   commonenum.LoginRealm
	RoleIDs []int64
}

// RbacRoleReplacePermissionsReq 描述角色权限关系的整体替换。
type RbacRoleReplacePermissionsReq struct {
	RoleID        int64
	PermissionIDs []int64
	UpdatedBy     int64
}

// RbacRolePageUserRolesReq 描述账号在指定登录域的有效角色授权查询。
type RbacRolePageUserRolesReq struct {
	UserID int64
	Realm  commonenum.LoginRealm
}

// RbacRoleReplaceUserRolesReq 描述账号在指定登录域的完整角色授权集合。
type RbacRoleReplaceUserRolesReq struct {
	UserID      int64
	Realm       commonenum.LoginRealm
	Assignments []RbacRoleReplaceUserRolesAssignment
}

// RbacRoleReplaceUserRolesAssignment 描述完整授权集合中的一项角色授权。
type RbacRoleReplaceUserRolesAssignment struct {
	RoleID    int64
	GrantedBy int64
	ExpiresAt *time.Time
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
