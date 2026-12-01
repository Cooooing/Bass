package repo

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacRoleRepo interface {
	EnsureRoot(ctx context.Context, req *EnsureRootReq) error
	GetRole(ctx context.Context, req *GetRoleReq) (*model.RbacRole, error)
	PageRoles(ctx context.Context, page *commonmodel.PageReq, req *PageRolesReq) (*model.RbacRolePage, error)
	PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *PageAccountRolesReq) (*model.RbacRolePage, error)
	UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error)
	DeleteRole(ctx context.Context, req *DeleteRoleReq) error
	SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error
	GrantRole(ctx context.Context, req *GrantRoleReq) error
	RevokeRole(ctx context.Context, req *RevokeRoleReq) error
}

type EnsureRootReq struct {
	Username string
	Password string
	RoleName string
}

type UpsertRoleReq struct {
	ID          int64
	Name        string
	Description string
	Enabled     bool
	OperatorID  int64
}

type GetRoleReq struct{ ID int64 }
type PageRolesReq struct{ Keyword string }
type PageAccountRolesReq struct{ UserID int64 }
type DeleteRoleReq struct {
	ID         int64
	OperatorID int64
}
type SetRolePermissionsReq struct {
	RoleID        int64
	PermissionIDs []int64
	OperatorID    int64
}
type GrantRoleReq struct {
	UserID     int64
	RoleID     int64
	OperatorID int64
}
type RevokeRoleReq struct {
	UserID     int64
	RoleID     int64
	OperatorID int64
}
