package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
	"user/internal/enum"
)

type AccountRepo interface {
	Create(ctx context.Context, account *model.Account) (*model.Account, error)

	Update(ctx context.Context, account *model.Account) (*model.Account, error)
	UpdateProfile(ctx context.Context, profile *model.AccountProfileUpdate) (*model.Account, error)
	UpdateName(ctx context.Context, userID int64, name string) error
	UpdatePassword(ctx context.Context, userID int64, passwordHash string) error
	UpdateEmail(ctx context.Context, userID int64, email string) error
	UpdatePhone(ctx context.Context, userID int64, phone string) error
	AddStat(ctx context.Context, req *AccountAddStatReq) (*model.Account, error)

	UpdateStatus(ctx context.Context, userID int64, status enum.AccountStatus) (*model.Account, error)
	UnbanBanned(ctx context.Context, userIDs []int64) error

	ExistsByAccount(ctx context.Context, account string) (bool, error)
	Get(ctx context.Context, req *AccountGetReq) (*model.Account, error)
	List(ctx context.Context, req *AccountGetReq) ([]*model.Account, error)
	Map(ctx context.Context, req *AccountGetReq) (map[int64]*model.Account, error)
	Count(ctx context.Context, req *AccountGetReq) (int, error)
	Page(ctx context.Context, req *AccountGetReq, page *commonmodel.PageReq) (*AccountPageResp, error)
	Exist(ctx context.Context, req *AccountGetReq) (bool, error)
}

type AccountAddStatReq struct {
	UserID   int64
	StatType enum.AccountStatType
	Num      int32
}

type AccountGetReq struct {
	UserID          *int64
	IDAfter         *int64
	UserIDs         []int64
	Name            *string
	ExactName       *string
	Names           []string
	Nickname        *string
	Nicknames       []string
	Email           *string
	Emails          []string
	EmailConfigured *bool
	Phone           *string
	Phones          []string
	Account         *string
	MentionQuery    *string
	Keyword         *string
	Status          *enum.AccountStatus
	ExcludedUserIDs []int64
}

type AccountPageResp struct {
	Rows []*model.Account
	Page commonmodel.PageResp
}
