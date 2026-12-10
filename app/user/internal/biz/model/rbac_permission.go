package model

import (
	commonenum "common/pkg/enum"
	"time"

	"user/internal/enum"
)

type RbacPermission struct {
	ID          int64
	Realm       commonenum.LoginRealm
	Description *string
	Type        enum.RbacPermissionType
	ParentID    *int64
	Route       string
	Icon        *string
	Sort        int
	Enabled     bool
	APIIDs      []int64
	CreatedBy   *int64
	UpdatedBy   *int64
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
	Children    []*RbacPermission
}
