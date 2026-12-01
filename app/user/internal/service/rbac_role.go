package service

import (
	"context"
	"strings"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	v1 "common/proto/gen/user/v1"

	"user/internal/biz/model"
	"user/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RbacRoleService struct {
	v1.UnimplementedRbacRoleServiceServer
	rbacRoleUsecase *usecase.RbacRoleUsecase
}

func NewRbacRoleService(rbacRoleUsecase *usecase.RbacRoleUsecase) *RbacRoleService {
	return &RbacRoleService{rbacRoleUsecase: rbacRoleUsecase}
}

func (s *RbacRoleService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterRbacRoleServiceServer(gs, s)
}

func (s *RbacRoleService) RegisterHTTP(hs *http.Server) {}

func (s *RbacRoleService) EnsureRoot(ctx context.Context, req *v1.EnsureRoot_Req) (*v1.EnsureRoot_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	userID, roleID, err := s.rbacRoleUsecase.EnsureRoot(ctx, &usecase.EnsureRootReq{Username: strings.TrimSpace(req.GetUsername()), Password: req.GetPassword(), RoleName: strings.TrimSpace(req.GetRoleName())})
	if err != nil {
		return nil, err
	}
	return &v1.EnsureRoot_Resp{UserId: userID, RoleId: roleID}, nil
}

func (s *RbacRoleService) GetRole(ctx context.Context, req *v1.GetRole_Req) (*v1.GetRole_Resp, error) {
	if req == nil || req.GetId() == 0 {
		return nil, s.invalidArgument()
	}
	row, err := s.rbacRoleUsecase.GetRole(ctx, &usecase.GetRoleReq{RoleID: req.GetId()})
	if err != nil {
		return nil, err
	}
	return &v1.GetRole_Resp{Row: s.toProtoRole(row)}, nil
}

func (s *RbacRoleService) UpsertRole(ctx context.Context, req *v1.UpsertRole_Req) (*v1.UpsertRole_Resp, error) {
	if req == nil || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	row, err := s.rbacRoleUsecase.UpsertRole(ctx, &usecase.UpsertRoleReq{Row: &model.RbacRole{ID: req.GetId(), Name: strings.TrimSpace(req.GetName()), Description: strings.TrimSpace(req.GetDescription()), Enabled: req.GetEnabled()}, OperatorID: req.GetOperatorId(), RootRoleName: strings.TrimSpace(req.GetRootRoleName())})
	if err != nil {
		return nil, err
	}
	return &v1.UpsertRole_Resp{Row: s.toProtoRole(row)}, nil
}

func (s *RbacRoleService) DeleteRole(ctx context.Context, req *v1.DeleteRole_Req) (*v1.DeleteRole_Resp, error) {
	if req == nil || req.GetId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	return &v1.DeleteRole_Resp{}, s.rbacRoleUsecase.DeleteRole(ctx, &usecase.DeleteRoleReq{RoleID: req.GetId(), RootRoleName: strings.TrimSpace(req.GetRootRoleName())})
}

func (s *RbacRoleService) PageRoles(ctx context.Context, req *v1.PageRoles_Req) (*v1.PageRoles_Resp, error) {
	rows, page, err := s.rbacRoleUsecase.PageRoles(ctx, &usecase.PageRolesReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Keyword: strings.TrimSpace(req.GetKeyword())})
	if err != nil {
		return nil, err
	}
	resp := &v1.PageRoles_Resp{Rows: make([]*v1.RbacRole, 0, len(rows)), Page: page.ToProto()}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoRole(row))
	}
	return resp, nil
}

func (s *RbacRoleService) PageUserRoles(ctx context.Context, req *v1.PageUserRoles_Req) (*v1.PageUserRoles_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, s.invalidArgument()
	}
	rows, page, err := s.rbacRoleUsecase.PageUserRoles(ctx, &usecase.PageUserRolesReq{UserID: req.GetUserId(), Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	resp := &v1.PageUserRoles_Resp{Rows: make([]*v1.RbacRole, 0, len(rows)), Page: page.ToProto()}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoRole(row))
	}
	return resp, nil
}

func (s *RbacRoleService) SetRolePermissions(ctx context.Context, req *v1.SetRolePermissions_Req) (*v1.SetRolePermissions_Resp, error) {
	if req == nil || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	return &v1.SetRolePermissions_Resp{}, s.rbacRoleUsecase.SetRolePermissions(ctx, &usecase.SetRolePermissionsReq{RoleID: req.GetRoleId(), PermissionIDs: req.GetPermissionIds(), OperatorID: req.GetOperatorId(), RootRoleName: strings.TrimSpace(req.GetRootRoleName())})
}

func (s *RbacRoleService) GrantRole(ctx context.Context, req *v1.GrantRole_Req) (*v1.GrantRole_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	return &v1.GrantRole_Resp{}, s.rbacRoleUsecase.GrantRole(ctx, &usecase.GrantRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), OperatorID: req.GetOperatorId(), RootRoleName: strings.TrimSpace(req.GetRootRoleName())})
}

func (s *RbacRoleService) RevokeRole(ctx context.Context, req *v1.RevokeRole_Req) (*v1.RevokeRole_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	return &v1.RevokeRole_Resp{}, s.rbacRoleUsecase.RevokeRole(ctx, &usecase.RevokeRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), RootRoleName: strings.TrimSpace(req.GetRootRoleName())})
}

func (s *RbacRoleService) invalidArgument() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
}

func (s *RbacRoleService) toProtoRole(row *model.RbacRole) *v1.RbacRole {
	if row == nil {
		return nil
	}
	resp := &v1.RbacRole{Id: row.ID, Name: row.Name, Description: row.Description, Enabled: row.Enabled, PermissionIds: row.PermissionIDs}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}
