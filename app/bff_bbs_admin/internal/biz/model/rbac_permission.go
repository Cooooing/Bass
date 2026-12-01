package model

import "time"

type RbacPermission struct {
	ID        int64
	Code      string
	Name      string
	Type      string
	ParentID  *int64
	Route     *string
	Icon      *string
	Sort      int32
	Enabled   bool
	APIIDs    []int64
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

type RbacPermissionPage struct {
	Rows  []*RbacPermission
	Page  int64
	Size  int64
	Total int64
}
