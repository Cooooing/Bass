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
