package rpc

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

// RbacAccountRepo 定义后台账号目录读取能力。
type RbacAccountRepo interface {
	EnsureAccount(ctx context.Context, req *EnsureAccountReq) (int64, error)
	PageAccounts(ctx context.Context, page *commonmodel.PageReq, req *PageAccountsReq) (*model.RbacAccountPage, error)
	GetAccount(ctx context.Context, req *GetAccountReq) (*model.RbacAccount, error)
	MapAccounts(ctx context.Context, req *MapAccountsReq) (map[int64]*model.RbacAccount, error)
}

type EnsureAccountReq struct {
	Name     string
	Password string
}

// PageAccountsReq 定义后台账号目录筛选和分页条件。
type PageAccountsReq struct {
	ID       *int64
	Name     *string
	Nickname *string
	Email    *string
	Phone    *string
	Status   *string
}

type GetAccountReq struct {
	UserID int64
	Name   *string
}
type MapAccountsReq struct{ UserIDs []int64 }
