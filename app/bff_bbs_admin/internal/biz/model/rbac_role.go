package model

import "time"

type RbacRole struct {
	ID            int64
	Name          string
	Description   string
	Enabled       bool
	PermissionIDs []int64
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

type RbacRolePage struct {
	Rows  []*RbacRole
	Page  int64
	Size  int64
	Total int64
}
