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

func (r *RbacAccountRepo) EnsureAccount(ctx context.Context, req *contractrpc.EnsureAccountReq) (int64, error) {
	resp, err := r.userClient.Account.EnsureAccount(ctx, &userv1.EnsureAccount_Req{Name: req.Name, Password: req.Password})
	if err != nil {
		return 0, err
	}
	return resp.GetUserId(), nil
}

func (r *RbacAccountRepo) PageAccounts(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageAccountsReq) (*model.RbacAccountPage, error) {
	request := &userv1.PageAccounts_Req{Id: req.ID, Name: req.Name, Nickname: req.Nickname, Email: req.Email, Phone: req.Phone, Page: page.ToProto()}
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
	response, err := r.userClient.Account.GetAccount(ctx, &userv1.GetAccount_Req{UserId: req.UserID, Name: req.Name})
	if err != nil {
		return nil, err
	}
	return r.accountFromUser(response.GetAccount()), nil
}

func (r *RbacAccountRepo) MapAccounts(ctx context.Context, req *contractrpc.MapAccountsReq) (map[int64]*model.RbacAccount, error) {
	if req == nil || len(req.UserIDs) == 0 {
		return map[int64]*model.RbacAccount{}, nil
	}
	response, err := r.userClient.Account.MapAccounts(ctx, &userv1.MapAccounts_Req{Query: &userv1.MapAccounts_Req_AccountQuery{UserIds: req.UserIDs}})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RbacAccount, len(response.GetAccounts()))
	for id, row := range response.GetAccounts() {
		result[id] = r.accountFromUser(row)
	}
	return result, nil
}

func (r *RbacAccountRepo) accountFromUser(row *userv1.AccountInfo) *model.RbacAccount {
	if row == nil || row.GetBasic() == nil {
		return nil
	}
	basic := row.GetBasic()
	result := &model.RbacAccount{ID: basic.GetId(), Name: basic.GetName(), Nickname: basic.Nickname, AvatarAssetID: basic.AvatarAssetId, Status: strings.TrimPrefix(strings.ToLower(basic.GetStatus().String()), "account_status_")}
	if contact := row.GetContact(); contact != nil {
		result.Email = contact.Email
		result.Phone = contact.Phone
	}
	if basic.GetCreatedAt() != nil {
		result.CreatedAt = new(basic.GetCreatedAt().AsTime())
	}
	return result
}
