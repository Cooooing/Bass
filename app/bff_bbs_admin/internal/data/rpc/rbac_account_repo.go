package rpc

import (
	"context"
	"strings"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	userenumv1 "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
)

var _ contractrpc.RbacAccountRepo = (*RbacAccountRepo)(nil)

// RbacAccountRepo 适配 User 账号目录读取接口。
type RbacAccountRepo struct {
	userClient *rpc.UserClient
}

func NewRbacAccountRepo(userClient *rpc.UserClient) contractrpc.RbacAccountRepo {
	return &RbacAccountRepo{userClient: userClient}
}

func (r *RbacAccountRepo) PageAccounts(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageAccountsReq) (*model.RbacAccountPage, error) {
	request := &userv1.PageAccounts_Req{Keyword: req.Keyword, Page: page.ToProto()}
	if req.Status != nil {
		status, ok := userenumv1.AccountStatus_value["ACCOUNT_STATUS_"+strings.ToUpper(*req.Status)]
		if ok {
			value := userenumv1.AccountStatus(status)
			request.Status = &value
		}
	}
	response, err := r.userClient.Account.PageAccounts(ctx, request)
	if err != nil {
		return nil, err
	}
	result := &model.RbacAccountPage{Rows: make([]*model.RbacAccount, 0, len(response.GetRows()))}
	for _, row := range response.GetRows() {
		result.Rows = append(result.Rows, r.accountFromUser(row))
	}
	if page := response.GetPage(); page != nil {
		result.Total = page.GetTotal()
		result.Page = page.GetPage()
		result.Size = page.GetSize()
	}
	return result, nil
}

func (r *RbacAccountRepo) GetAccount(ctx context.Context, req *contractrpc.GetAccountReq) (*model.RbacAccount, error) {
	response, err := r.userClient.Account.GetAccount(ctx, &userv1.GetAccount_Req{UserId: req.UserID})
	if err != nil {
		return nil, err
	}
	return r.accountFromUser(response.GetAccount().GetBasic()), nil
}

func (r *RbacAccountRepo) accountFromUser(row *userv1.AccountBasic) *model.RbacAccount {
	if row == nil {
		return nil
	}
	result := &model.RbacAccount{ID: row.GetId(), Name: row.GetName(), Nickname: row.Nickname, Status: strings.TrimPrefix(strings.ToLower(row.GetStatus().String()), "account_status_")}
	if row.GetCreatedAt() != nil {
		result.CreatedAt = new(row.GetCreatedAt().AsTime())
	}
	return result
}
