package service

import (
	"context"
	"math"
	"time"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	cerrors "common/proto/gen/common/errors/v1"
	v1 "common/proto/gen/user/v1"

	"user/internal/biz/model"
	"user/internal/biz/usecase"
	"user/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RbacAuthorizationService struct {
	v1.UnimplementedRbacAuthorizationServiceServer
	rbacAuthorizationUsecase *usecase.RbacAuthorizationUsecase
}

func NewRbacAuthorizationService(rbacAuthorizationUsecase *usecase.RbacAuthorizationUsecase) *RbacAuthorizationService {
	return &RbacAuthorizationService{rbacAuthorizationUsecase: rbacAuthorizationUsecase}
}

func (s *RbacAuthorizationService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterRbacAuthorizationServiceServer(gs, s)
}

func (s *RbacAuthorizationService) RegisterHTTP(hs *http.Server) {}

func (s *RbacAuthorizationService) CheckLoginEligibility(ctx context.Context, req *v1.CheckLoginEligibility_Req) (*v1.CheckLoginEligibility_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	allowed, err := s.rbacAuthorizationUsecase.CheckLoginEligibility(ctx, req.GetUserId(), realm)
	return &v1.CheckLoginEligibility_Resp{Allowed: allowed}, err
}

func (s *RbacAuthorizationService) GetPrincipal(ctx context.Context, req *v1.GetPrincipal_Req) (*v1.GetPrincipal_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	authorization, err := s.rbacAuthorizationUsecase.Authorization(ctx, &usecase.AuthorizationReq{Realm: realm, UserID: req.GetUserId(), CacheTTL: s.durationValue(req.GetCacheTtl()), IsRoot: req.GetIsRoot()})
	if err != nil {
		return nil, err
	}
	resp := &v1.GetPrincipal_Resp{Roles: make([]*v1.RbacRole, 0, len(authorization.Roles)), Permissions: make([]*v1.RbacPermission, 0, len(authorization.Permissions))}
	for _, role := range authorization.Roles {
		resp.Roles = append(resp.Roles, s.toProtoRole(role))
	}
	for _, permission := range authorization.Permissions {
		resp.Permissions = append(resp.Permissions, s.toProtoPermission(permission))
	}
	resp.ApiCodes = authorization.APICodes
	return resp, nil
}

func (s *RbacAuthorizationService) invalidArgument() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
}

func (s *RbacAuthorizationService) durationValue(value *durationpb.Duration) time.Duration {
	if value == nil || !value.IsValid() {
		return 0
	}
	return value.AsDuration()
}

func (s *RbacAuthorizationService) toProtoRole(row *model.RbacRole) *v1.RbacRole {
	if row == nil {
		return nil
	}
	resp := &v1.RbacRole{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}

func (s *RbacAuthorizationService) toProtoPermission(row *model.RbacPermission) *v1.RbacPermission {
	if row == nil {
		return nil
	}
	resp := &v1.RbacPermission{Id: row.ID, Type: enum.RbacPermissionTypeMap.MustToProto(row.Type), ParentId: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: s.sortValue(row.Sort), Enabled: row.Enabled, ApiIds: row.APIIDs}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}

func (s *RbacAuthorizationService) sortValue(value int) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	if value < math.MinInt32 {
		return math.MinInt32
	}
	return int32(value)
}
