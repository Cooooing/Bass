package service

import (
	"context"
	"strings"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	adminv1 "common/proto/gen/bff_bbs_admin/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *AdminRbacService) PageRoles(ctx context.Context, req *adminv1.PageRoles_Req) (*adminv1.PageRoles_Resp, error) {
	result, err := s.roleUsecase.PageRoles(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageRolesReq{Keyword: strings.TrimSpace(req.GetKeyword())})
	if err != nil {
		return nil, err
	}
	resp := &adminv1.PageRoles_Resp{Rows: make([]*adminv1.Role, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.roleToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) PageAccountRoles(ctx context.Context, req *adminv1.PageAccountRoles_Req) (*adminv1.PageAccountRoles_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	result, err := s.roleUsecase.PageAccountRoles(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageAccountRolesReq{UserID: req.GetUserId()})
	if err != nil {
		return nil, err
	}
	resp := &adminv1.PageAccountRoles_Resp{Rows: make([]*adminv1.Role, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.roleToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) UpsertRole(ctx context.Context, req *adminv1.UpsertRole_Req) (*adminv1.UpsertRole_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.roleUsecase.UpsertRole(ctx, &usecase.UpsertRoleReq{ID: req.GetId(), Name: strings.TrimSpace(req.GetName()), Description: strings.TrimSpace(req.GetDescription()), Enabled: req.GetEnabled(), OperatorID: operator})
	if err != nil {
		return nil, err
	}
	return &adminv1.UpsertRole_Resp{Row: s.roleToProto(row)}, nil
}

func (s *AdminRbacService) DeleteRole(ctx context.Context, req *adminv1.DeleteRole_Req) (*adminv1.DeleteRole_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &adminv1.DeleteRole_Resp{}, s.roleUsecase.DeleteRole(ctx, &usecase.DeleteRoleReq{ID: req.GetId(), OperatorID: operator})
}

func (s *AdminRbacService) SetRolePermissions(ctx context.Context, req *adminv1.SetRolePermissions_Req) (*adminv1.SetRolePermissions_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetRoleId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &adminv1.SetRolePermissions_Resp{}, s.roleUsecase.SetRolePermissions(ctx, &usecase.SetRolePermissionsReq{RoleID: req.GetRoleId(), PermissionIDs: req.GetPermissionIds(), OperatorID: operator})
}

func (s *AdminRbacService) GrantRole(ctx context.Context, req *adminv1.GrantRole_Req) (*adminv1.GrantRole_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &adminv1.GrantRole_Resp{}, s.roleUsecase.GrantRole(ctx, &usecase.GrantRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), OperatorID: operator})
}

func (s *AdminRbacService) RevokeRole(ctx context.Context, req *adminv1.RevokeRole_Req) (*adminv1.RevokeRole_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &adminv1.RevokeRole_Resp{}, s.roleUsecase.RevokeRole(ctx, &usecase.RevokeRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), OperatorID: operator})
}

func (s *AdminRbacService) roleToProto(row *model.RbacRole) *adminv1.Role {
	if row == nil {
		return nil
	}
	resp := &adminv1.Role{Id: row.ID, Name: row.Name, Description: row.Description, Enabled: row.Enabled, PermissionIds: row.PermissionIDs}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}
