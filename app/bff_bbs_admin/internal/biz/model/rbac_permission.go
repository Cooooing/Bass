package model

import (
	commonenum "common/pkg/enum"
	"time"
)

type RbacPermission struct {
	ID          int64
	Realm       commonenum.LoginRealm
	Description *string
	Type        string
	ParentID    *int64
	Route       string
	Icon        *string
	Sort        int32
	Enabled     bool
	APIIDs      []int64
	CreatedBy   *RbacAccountReference
	UpdatedBy   *RbacAccountReference
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
	Children    []*RbacPermission
}

type RbacPermissionPage struct {
	Rows  []*RbacPermission
	Page  int64
	Size  int64
	Total int64
}
