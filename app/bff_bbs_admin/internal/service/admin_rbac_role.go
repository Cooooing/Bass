package service

import (
	"context"
	"strings"
	"time"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *AdminRbacService) PageRoles(ctx context.Context, req *adminuserv1.PageRoles_Req) (*adminuserv1.PageRoles_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	result, err := s.roleUsecase.PageRoles(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageRolesReq{Realm: realm.String(), Name: req.Name, Enabled: req.Enabled})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.PageRoles_Resp{Rows: make([]*adminuserv1.Role, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.roleToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) PageAccountRoles(ctx context.Context, req *adminuserv1.PageAccountRoles_Req) (*adminuserv1.PageAccountRoles_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	result, err := s.roleUsecase.PageAccountRoles(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageAccountRolesReq{UserID: req.GetUserId(), Realm: realm.String()})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.PageAccountRoles_Resp{Rows: make([]*adminuserv1.AccountRole, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.accountRoleToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) UpsertRole(ctx context.Context, req *adminuserv1.UpsertRole_Req) (*adminuserv1.UpsertRole_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	row, err := s.roleUsecase.UpsertRole(ctx, &usecase.UpsertRoleReq{ID: req.GetId(), Realm: realm.String(), Name: strings.TrimSpace(req.GetName()), Description: strings.TrimSpace(req.GetDescription()), Enabled: req.Enabled, OperatorID: operator})
	if err != nil {
		return nil, err
	}
	return &adminuserv1.UpsertRole_Resp{Row: s.roleToProto(row)}, nil
}

func (s *AdminRbacService) DeleteRole(ctx context.Context, req *adminuserv1.DeleteRole_Req) (*adminuserv1.DeleteRole_Resp, error) {
	if req == nil || req.GetId() == 0 {
		return nil, s.invalidArgument()
	}
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &adminuserv1.DeleteRole_Resp{}, s.roleUsecase.DeleteRole(ctx, &usecase.DeleteRoleReq{ID: req.GetId(), Realm: realm.String(), OperatorID: operator})
}

func (s *AdminRbacService) SetRolePermissions(ctx context.Context, req *adminuserv1.SetRolePermissions_Req) (*adminuserv1.SetRolePermissions_Resp, error) {
	if req == nil || req.GetRoleId() == 0 {
		return nil, s.invalidArgument()
	}
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &adminuserv1.SetRolePermissions_Resp{}, s.roleUsecase.SetRolePermissions(ctx, &usecase.SetRolePermissionsReq{RoleID: req.GetRoleId(), Realm: realm.String(), PermissionIDs: req.GetPermissionIds(), OperatorID: operator})
}

func (s *AdminRbacService) SetAccountRoles(ctx context.Context, req *adminuserv1.SetAccountRoles_Req) (*adminuserv1.SetAccountRoles_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, s.invalidArgument()
	}
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	assignments := make([]usecase.AccountRoleAssignment, 0, len(req.GetAssignments()))
	now := time.Now()
	for _, assignment := range req.GetAssignments() {
		if assignment == nil || assignment.GetRoleId() == 0 {
			return nil, s.invalidArgument()
		}
		item := usecase.AccountRoleAssignment{RoleID: assignment.GetRoleId()}
		if assignment.GetExpiresAt() != nil {
			value := assignment.GetExpiresAt().AsTime()
			if !value.After(now) {
				return nil, s.invalidArgument()
			}
			item.ExpiresAt = &value
		}
		assignments = append(assignments, item)
	}
	if err = s.roleUsecase.SetAccountRoles(ctx, &usecase.SetAccountRolesReq{UserID: req.GetUserId(), Realm: realm.String(), Assignments: assignments, OperatorID: operator}); err != nil {
		return nil, err
	}
	return &adminuserv1.SetAccountRoles_Resp{}, nil
}

func (s *AdminRbacService) roleToProto(row *model.RbacRole) *adminuserv1.Role {
	if row == nil {
		return nil
	}
	resp := &adminuserv1.Role{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, PermissionIds: row.PermissionIDs, CreatedBy: s.accountReferenceToProto(row.CreatedBy), UpdatedBy: s.accountReferenceToProto(row.UpdatedBy)}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}

func (s *AdminRbacService) accountRoleToProto(row *model.RbacAccountRole) *adminuserv1.AccountRole {
	if row == nil {
		return nil
	}
	resp := &adminuserv1.AccountRole{Role: s.roleToProto(row.Role), GrantedBy: s.accountReferenceToProto(row.GrantedBy)}
	if row.ExpiresAt != nil {
		resp.ExpiresAt = timestamppb.New(*row.ExpiresAt)
	}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}

func (s *AdminRbacService) accountReferenceToProto(row *model.RbacAccountReference) *adminuserv1.AccountReference {
	if row == nil {
		return nil
	}
	return &adminuserv1.AccountReference{Id: row.ID, Name: row.Name, Nickname: row.Nickname}
}
func (s *AdminRbacService) invalidArgument() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
}
