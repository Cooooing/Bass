package service

import (
	"context"
	"strings"
	"time"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	commonenumv1 "common/proto/gen/common/enums/v1"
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

func (s *RbacRoleService) ExistRole(ctx context.Context, req *v1.ExistRole_Req) (*v1.ExistRole_Resp, error) {
	if req == nil || req.UserId != nil && req.GetUserId() <= 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	var name *string
	if req.Name != nil {
		value := strings.TrimSpace(req.GetName())
		name = &value
	}
	exists, expiresAt, err := s.rbacRoleUsecase.ExistRole(ctx, &usecase.ExistRoleReq{Realm: realm, Name: name, UserID: req.UserId, Enabled: req.Enabled})
	resp := &v1.ExistRole_Resp{Exists: exists}
	if expiresAt != nil {
		resp.ExpiresAt = timestamppb.New(*expiresAt)
	}
	return resp, err
}

func (s *RbacRoleService) GetRole(ctx context.Context, req *v1.GetRole_Req) (*v1.GetRole_Resp, error) {
	if req == nil || req.GetId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	row, err := s.rbacRoleUsecase.GetRole(ctx, &usecase.GetRoleReq{RoleID: req.GetId(), Realm: realm})
	if err != nil {
		return nil, err
	}
	return &v1.GetRole_Resp{Row: s.toProtoRole(row)}, nil
}

func (s *RbacRoleService) MapRoles(ctx context.Context, req *v1.MapRoles_Req) (*v1.MapRoles_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	rows, err := s.rbacRoleUsecase.MapRoles(ctx, &usecase.MapRolesReq{RoleIDs: req.GetIds(), Realm: realm})
	if err != nil {
		return nil, err
	}
	resp := &v1.MapRoles_Resp{Rows: make([]*v1.RbacRole, 0, len(rows))}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoRole(row))
	}
	return resp, nil
}

func (s *RbacRoleService) UpsertRole(ctx context.Context, req *v1.UpsertRole_Req) (*v1.UpsertRole_Resp, error) {
	if req == nil || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	row, err := s.rbacRoleUsecase.UpsertRole(ctx, &usecase.UpsertRoleReq{ID: req.GetId(), Realm: realm, Name: strings.TrimSpace(req.GetName()), Description: strings.TrimSpace(req.GetDescription()), Enabled: req.Enabled, OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpsertRole_Resp{Row: s.toProtoRole(row)}, nil
}

func (s *RbacRoleService) DeleteRole(ctx context.Context, req *v1.DeleteRole_Req) (*v1.DeleteRole_Resp, error) {
	if req == nil || req.GetId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &v1.DeleteRole_Resp{}, s.rbacRoleUsecase.DeleteRole(ctx, &usecase.DeleteRoleReq{RoleID: req.GetId(), Realm: realm})
}

func (s *RbacRoleService) PageRoles(ctx context.Context, req *v1.PageRoles_Req) (*v1.PageRoles_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	name := req.Name
	if name != nil {
		value := strings.TrimSpace(*name)
		if value == "" {
			name = nil
		} else {
			name = &value
		}
	}
	rows, page, err := s.rbacRoleUsecase.PageRoles(ctx, &usecase.PageRolesReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Realm: realm, Name: name, Enabled: req.Enabled})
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
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	rows, page, err := s.rbacRoleUsecase.PageUserRoles(ctx, &usecase.PageUserRolesReq{UserID: req.GetUserId(), Page: commonmodel.PageReqFromProto(req.GetPage()), Realm: realm})
	if err != nil {
		return nil, err
	}
	resp := &v1.PageUserRoles_Resp{Rows: make([]*v1.RbacUserRole, 0, len(rows)), Page: page.ToProto()}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoUserRole(row))
	}
	return resp, nil
}

func (s *RbacRoleService) SetRolePermissions(ctx context.Context, req *v1.SetRolePermissions_Req) (*v1.SetRolePermissions_Resp, error) {
	if req == nil || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &v1.SetRolePermissions_Resp{}, s.rbacRoleUsecase.SetRolePermissions(ctx, &usecase.SetRolePermissionsReq{RoleID: req.GetRoleId(), Realm: realm, PermissionIDs: req.GetPermissionIds(), OperatorID: req.GetOperatorId()})
}

func (s *RbacRoleService) GrantRole(ctx context.Context, req *v1.GrantRole_Req) (*v1.GrantRole_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &v1.GrantRole_Resp{}, s.rbacRoleUsecase.GrantRole(ctx, &usecase.GrantRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), Realm: realm, OperatorID: req.GetOperatorId()})
}

func (s *RbacRoleService) RevokeRole(ctx context.Context, req *v1.RevokeRole_Req) (*v1.RevokeRole_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetRoleId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &v1.RevokeRole_Resp{}, s.rbacRoleUsecase.RevokeRole(ctx, &usecase.RevokeRoleReq{UserID: req.GetUserId(), RoleID: req.GetRoleId(), Realm: realm})
}

func (s *RbacRoleService) SetUserRoles(ctx context.Context, req *v1.SetUserRoles_Req) (*v1.SetUserRoles_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := s.realm(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	assignments := make([]usecase.SetUserRolesAssignment, 0, len(req.GetAssignments()))
	for _, assignment := range req.GetAssignments() {
		if assignment == nil || assignment.GetRoleId() == 0 {
			return nil, s.invalidArgument()
		}
		var expiresAt *time.Time
		if assignment.GetExpiresAt() != nil {
			value := assignment.GetExpiresAt().AsTime()
			expiresAt = &value
		}
		assignments = append(assignments, usecase.SetUserRolesAssignment{RoleID: assignment.GetRoleId(), ExpiresAt: expiresAt})
	}
	if err := s.rbacRoleUsecase.SetUserRoles(ctx, &usecase.SetUserRolesReq{UserID: req.GetUserId(), Realm: realm, Assignments: assignments, OperatorID: req.GetOperatorId()}); err != nil {
		return nil, err
	}
	return &v1.SetUserRoles_Resp{}, nil
}

func (s *RbacRoleService) realm(value commonenumv1.LoginRealm) (commonenum.LoginRealm, bool) {
	return commonenum.LoginRealmMap.ToEnum(value)
}

func (s *RbacRoleService) invalidArgument() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
}

func (s *RbacRoleService) toProtoRole(row *model.RbacRole) *v1.RbacRole {
	if row == nil {
		return nil
	}
	resp := &v1.RbacRole{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, PermissionIds: row.PermissionIDs, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}

func (s *RbacRoleService) toProtoUserRole(row *model.RbacUserRole) *v1.RbacUserRole {
	if row == nil {
		return nil
	}
	resp := &v1.RbacUserRole{Role: s.toProtoRole(row.Role), GrantedBy: row.GrantedBy}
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
