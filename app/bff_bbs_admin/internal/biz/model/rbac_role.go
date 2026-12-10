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
	CreatedBy     *RbacAccountReference
	UpdatedBy     *RbacAccountReference
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

type RbacRolePage struct {
	Rows  []*RbacRole
	Page  int64
	Size  int64
	Total int64
}

type RbacAccountRole struct {
	Role      *RbacRole
	GrantedBy *RbacAccountReference
	ExpiresAt *time.Time
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

type RbacAccountRolePage struct {
	Rows  []*RbacAccountRole
	Page  int64
	Size  int64
	Total int64
}
