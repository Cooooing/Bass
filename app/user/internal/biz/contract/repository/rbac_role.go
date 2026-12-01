package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"
	"time"

	"user/internal/biz/model"
)

type RbacRoleRepo interface {
	GetRole(ctx context.Context, realm commonenum.LoginRealm, roleID int64) (*model.RbacRole, error)
	GetRoleByName(ctx context.Context, realm commonenum.LoginRealm, name string) (*model.RbacRole, error)
	ListRoles(ctx context.Context, realm commonenum.LoginRealm) ([]*model.RbacRole, error)
	PageRoles(ctx context.Context, realm commonenum.LoginRealm, page *commonmodel.PageReq, keyword string) ([]*model.RbacRole, *commonmodel.PageResp, error)
	ListRolesByUser(ctx context.Context, realm commonenum.LoginRealm, userID int64) ([]*model.RbacRole, error)
	PageRolesByUser(ctx context.Context, realm commonenum.LoginRealm, userID int64, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error)
	ListUserIDsByRole(ctx context.Context, roleID int64) ([]int64, error)
	SaveRole(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error)
	DeleteRole(ctx context.Context, realm commonenum.LoginRealm, roleID int64) error
	ListPermissionIDsByRole(ctx context.Context, roleIDs []int64) ([]int64, error)
	ReplaceRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error
	GrantRole(ctx context.Context, userID int64, roleID int64, grantedBy int64, expiresAt *time.Time) error
	RevokeRole(ctx context.Context, userID int64, roleID int64) error
}
