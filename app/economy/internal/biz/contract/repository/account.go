package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"economy/internal/biz/model"
)

type AccountRepo interface {
	Ensure(ctx context.Context, userID int64) (*model.Account, error)
	Save(ctx context.Context, account *model.Account) (*model.Account, error)
	UpdateBalance(ctx context.Context, req *AccountUpdateBalanceReq) (*model.Account, error)
	Get(ctx context.Context, req *AccountGetReq) (*model.Account, error)
	List(ctx context.Context, req *AccountGetReq) ([]*model.Account, error)
	Map(ctx context.Context, req *AccountGetReq) (map[int64]*model.Account, error)
	Count(ctx context.Context, req *AccountGetReq) (int, error)
	Exist(ctx context.Context, req *AccountGetReq) (bool, error)
	Page(ctx context.Context, req *AccountGetReq, page *commonmodel.PageReq) (*AccountPageResp, error)
}

type AccountGetReq struct {
	ID      *int64
	IDs     []int64
	UserID  *int64
	UserIDs []int64
}

type AccountUpdateBalanceReq struct {
	UserID       int64
	BalanceDelta int64
	FrozenDelta  int64
	IncomeDelta  int64
	ExpenseDelta int64
	BalanceMin   *int64
	FrozenMin    *int64
	AvailableMin *int64
}

type AccountPageResp struct {
	Rows []*model.Account
	Page *commonmodel.PageResp
}
