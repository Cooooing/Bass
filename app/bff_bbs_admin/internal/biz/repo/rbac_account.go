package repo

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

// RbacAccountRepo 定义后台账号目录读取能力。
type RbacAccountRepo interface {
	PageAccounts(ctx context.Context, page *commonmodel.PageReq, req *PageAccountsReq) (*model.RbacAccountPage, error)
	GetAccount(ctx context.Context, req *GetAccountReq) (*model.RbacAccount, error)
}

// PageAccountsReq 定义后台账号目录筛选和分页条件。
type PageAccountsReq struct {
	Keyword string
	Status  *string
}

type GetAccountReq struct{ UserID int64 }
