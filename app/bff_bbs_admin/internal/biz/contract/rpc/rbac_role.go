package rpc

import (
	"context"
	"time"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacRoleRepo interface {
	ExistRole(ctx context.Context, req *ExistRoleReq) (bool, *time.Time, error)
	GetRole(ctx context.Context, req *GetRoleReq) (*model.RbacRole, error)
	MapRoles(ctx context.Context, req *MapRolesReq) (map[int64]*model.RbacRole, error)
	PageRoles(ctx context.Context, page *commonmodel.PageReq, req *PageRolesReq) (*model.RbacRolePage, error)
	PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *PageAccountRolesReq) (*model.RbacAccountRolePage, error)
	UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error)
	DeleteRole(ctx context.Context, req *DeleteRoleReq) error
	SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error
	SetAccountRoles(ctx context.Context, req *SetAccountRolesReq) error
	GrantRole(ctx context.Context, req *GrantRoleReq) error
}

type ExistRoleReq struct {
	Realm   string
	Name    string
	UserID  int64
	Enabled bool
}

type UpsertRoleReq struct {
	ID          int64
	Realm       string
	Name        string
	Description string
	Enabled     *bool
	OperatorID  int64
}

type GetRoleReq struct {
	ID    int64
	Realm string
}
type MapRolesReq struct {
	IDs   []int64
	Realm string
}
type PageRolesReq struct {
	Realm   string
	Name    *string
	Enabled *bool
}
type PageAccountRolesReq struct {
	UserID int64
	Realm  string
}
type DeleteRoleReq struct {
	ID         int64
	Realm      string
	OperatorID int64
}
type SetRolePermissionsReq struct {
	RoleID        int64
	Realm         string
	PermissionIDs []int64
	OperatorID    int64
}
type SetAccountRolesReq struct {
	UserID      int64
	Realm       string
	Assignments []AccountRoleAssignment
	OperatorID  int64
}

type GrantRoleReq struct {
	UserID     int64
	RoleID     int64
	Realm      string
	OperatorID int64
}
type AccountRoleAssignment struct {
	RoleID    int64
	ExpiresAt *time.Time
}
