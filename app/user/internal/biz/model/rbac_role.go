package model

import (
	commonenum "common/pkg/enum"
	"time"
)

type RbacRole struct {
	ID            int64
	Realm         commonenum.LoginRealm
	Name          string
	Description   string
	Enabled       bool
	PermissionIDs []int64
	CreatedBy     *int64
	UpdatedBy     *int64
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

// RbacUserRole 表示账号在一个登录域内取得的角色授权事实。
type RbacUserRole struct {
	Role      *RbacRole
	GrantedBy int64
	ExpiresAt *time.Time
	CreatedAt *time.Time
	UpdatedAt *time.Time
}
