package usecase

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

// RbacAccountUsecase 编排后台账号目录读取。
type RbacAccountUsecase struct {
	repo contractrpc.RbacAccountRepo
}

// PageRbacAccountsReq 定义后台账号目录查询条件。
type PageRbacAccountsReq struct {
	Keyword string
	Status  *string
}

type GetAccountReq struct{ UserID int64 }

func NewRbacAccountUsecase(repo contractrpc.RbacAccountRepo) *RbacAccountUsecase {
	return &RbacAccountUsecase{repo: repo}
}

func (u *RbacAccountUsecase) PageAccounts(ctx context.Context, page *commonmodel.PageReq, req *PageRbacAccountsReq) (*model.RbacAccountPage, error) {
	return u.repo.PageAccounts(ctx, page, &contractrpc.PageAccountsReq{Keyword: req.Keyword, Status: req.Status})
}

func (u *RbacAccountUsecase) GetAccount(ctx context.Context, req *GetAccountReq) (*model.RbacAccount, error) {
	return u.repo.GetAccount(ctx, &contractrpc.GetAccountReq{UserID: req.UserID})
}
