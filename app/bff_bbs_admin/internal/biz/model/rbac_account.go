package model

import "time"

// RbacAccountReference 表示授权记录中可展示的轻量账号信息。
type RbacAccountReference struct {
	ID       int64
	Name     string
	Nickname *string
}

// RbacAccount 表示后台账号目录中可见的账号基础资料。
type RbacAccount struct {
	ID            int64
	Name          string
	Nickname      *string
	Email         *string
	Phone         *string
	AvatarAssetID *int64
	Status        string
	CreatedAt     *time.Time
}

// RbacAccountPage 表示后台账号目录的分页结果。
type RbacAccountPage struct {
	Rows  []*RbacAccount
	Total int64
	Page  int64
	Size  int64
}
