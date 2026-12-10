package service

import (
	"context"
	"math"
	"strings"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	v1 "common/proto/gen/user/v1"

	"user/internal/biz/model"
	"user/internal/biz/usecase"
	"user/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RbacPermissionService struct {
	v1.UnimplementedRbacPermissionServiceServer
	rbacPermissionUsecase *usecase.RbacPermissionUsecase
}

func NewRbacPermissionService(rbacPermissionUsecase *usecase.RbacPermissionUsecase) *RbacPermissionService {
	return &RbacPermissionService{rbacPermissionUsecase: rbacPermissionUsecase}
}

func (s *RbacPermissionService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterRbacPermissionServiceServer(gs, s)
}

func (s *RbacPermissionService) RegisterHTTP(hs *http.Server) {}

func (s *RbacPermissionService) UpsertPermission(ctx context.Context, req *v1.UpsertPermission_Req) (*v1.UpsertPermission_Resp, error) {
	if req == nil || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	permissionType, ok := enum.RbacPermissionTypeMap.ToEnum(req.GetType())
	if !ok {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	row, err := s.rbacPermissionUsecase.UpsertPermission(ctx, &usecase.UpsertPermissionReq{ID: req.GetId(), Realm: realm, Description: req.Description, Type: permissionType, ParentID: req.ParentId, Route: req.GetRoute(), Icon: req.Icon, Sort: int(req.GetSort()), Enabled: req.Enabled, APIIDs: req.GetApiIds(), OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpsertPermission_Resp{Row: s.toProtoPermission(row)}, nil
}

func (s *RbacPermissionService) DeletePermission(ctx context.Context, req *v1.DeletePermission_Req) (*v1.DeletePermission_Resp, error) {
	if req == nil || req.GetId() == 0 || req.GetOperatorId() == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &v1.DeletePermission_Resp{}, s.rbacPermissionUsecase.DeletePermission(ctx, realm, req.GetId())
}

func (s *RbacPermissionService) PagePermissions(ctx context.Context, req *v1.PagePermissions_Req) (*v1.PagePermissions_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	var permissionType *enum.RbacPermissionType
	if req.Type != nil {
		value, ok := enum.RbacPermissionTypeMap.ToEnum(req.GetType())
		if !ok {
			return nil, s.invalidArgument()
		}
		permissionType = &value
	}
	route := req.Route
	if route != nil {
		value := strings.TrimSpace(*route)
		if value == "" {
			route = nil
		} else {
			route = &value
		}
	}
	rows, page, err := s.rbacPermissionUsecase.PagePermissions(ctx, &usecase.PagePermissionsReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Realm: realm, Route: route, PermissionType: permissionType, Enabled: req.Enabled})
	if err != nil {
		return nil, err
	}
	resp := &v1.PagePermissions_Resp{Rows: make([]*v1.RbacPermission, 0, len(rows)), Page: page.ToProto()}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoPermission(row))
	}
	return resp, nil
}

func (s *RbacPermissionService) invalidArgument() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
}

func (s *RbacPermissionService) toProtoPermission(row *model.RbacPermission) *v1.RbacPermission {
	if row == nil {
		return nil
	}
	resp := &v1.RbacPermission{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), Description: row.Description, Type: enum.RbacPermissionTypeMap.MustToProto(row.Type), ParentId: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: s.sortValue(row.Sort), Enabled: row.Enabled, ApiIds: row.APIIDs, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	for _, child := range row.Children {
		resp.Children = append(resp.Children, s.toProtoPermission(child))
	}
	return resp
}

func (s *RbacPermissionService) sortValue(value int) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	if value < math.MinInt32 {
		return math.MinInt32
	}
	return int32(value)
}
