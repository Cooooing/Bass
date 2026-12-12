package service

import (
	"context"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	adminuserenumv1 "common/proto/gen/bff_bbs_admin/user/enum/v1"
	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *AdminRbacService) PageAccounts(ctx context.Context, req *adminuserv1.PageAccounts_Req) (*adminuserv1.PageAccounts_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var status *string
	if req.Status != nil {
		var value string
		switch req.GetStatus() {
		case adminuserenumv1.AccountStatus_ACCOUNT_STATUS_NORMAL:
			value = "normal"
		case adminuserenumv1.AccountStatus_ACCOUNT_STATUS_BANNED:
			value = "banned"
		case adminuserenumv1.AccountStatus_ACCOUNT_STATUS_CANCELLED:
			value = "cancelled"
		default:
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		status = &value
	}
	result, err := s.accountUsecase.PageAccounts(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageRbacAccountsReq{ID: req.Id, Name: req.Name, Nickname: req.Nickname, Email: req.Email, Phone: req.Phone, Status: status})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.PageAccounts_Resp{Rows: make([]*adminuserv1.RbacAccount, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.accountToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) accountToProto(row *model.RbacAccount) *adminuserv1.RbacAccount {
	if row == nil {
		return nil
	}
	resp := &adminuserv1.RbacAccount{Id: row.ID, Name: row.Name, Nickname: row.Nickname, Email: row.Email, Phone: row.Phone, AvatarAssetId: row.AvatarAssetID}
	switch row.Status {
	case "normal":
		resp.Status = adminuserenumv1.AccountStatus_ACCOUNT_STATUS_NORMAL
	case "banned":
		resp.Status = adminuserenumv1.AccountStatus_ACCOUNT_STATUS_BANNED
	case "cancelled":
		resp.Status = adminuserenumv1.AccountStatus_ACCOUNT_STATUS_CANCELLED
	default:
		resp.Status = adminuserenumv1.AccountStatus_ACCOUNT_STATUS_UNSPECIFIED
	}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	return resp
}
