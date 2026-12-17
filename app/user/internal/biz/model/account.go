package model

import (
	"time"

	"user/internal/enum"
)

// AccountListQuery 定义账号列表和映射查询的业务筛选条件。
type AccountListQuery struct {
	UserIDs         []int64
	Names           []string
	ExcludedUserIDs []int64
}

// AccountPageQuery 定义账号分页检索条件。
type AccountPageQuery struct {
	ID              *int64
	IDAfter         *int64
	Name            *string
	Nickname        *string
	Email           *string
	Phone           *string
	Status          *enum.AccountStatus
	EmailConfigured *bool
}

type Account struct {
	ID                int64
	Name              string
	Nickname          *string
	Password          string
	Email             *string
	Phone             *string
	URL               *string
	AvatarAssetID     *int64
	BackgroundAssetID *int64
	Introduction      *string
	Mbti              *string
	Status            *enum.AccountStatus
	FollowCount       *int32
	FollowerCount     *int32
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}

type AccountProfileUpdate struct {
	UserID            int64
	AvatarAssetID     *int64
	BackgroundAssetID *int64
	Nickname          *string
	URL               *string
	Introduction      *string
	Mbti              *string
	ClearMBTI         bool
}

type AccountAvailability struct {
	Name           *string
	Email          *string
	Phone          *string
	NameAvailable  bool
	EmailAvailable bool
	PhoneAvailable bool
}
