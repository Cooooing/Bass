package model

import "time"

// RbacAccount 表示后台账号目录中可见的账号基础资料。
type RbacAccount struct {
	ID        int64
	Name      string
	Nickname  *string
	Status    string
	CreatedAt *time.Time
}

// RbacAccountPage 表示后台账号目录的分页结果。
type RbacAccountPage struct {
	Rows  []*RbacAccount
	Total int64
	Page  int64
	Size  int64
}
