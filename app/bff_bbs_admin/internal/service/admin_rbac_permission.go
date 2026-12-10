package service

import (
	"context"
	"strings"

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

func (s *AdminRbacService) PagePermissions(ctx context.Context, req *adminuserv1.PagePermissions_Req) (*adminuserv1.PagePermissions_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	result, err := s.permissionUsecase.PagePermissions(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PagePermissionsReq{Realm: realm.String(), Route: req.Route, Type: req.Type, Enabled: req.Enabled})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.PagePermissions_Resp{Rows: make([]*adminuserv1.Permission, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.permissionToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) UpsertPermission(ctx context.Context, req *adminuserv1.UpsertPermission_Req) (*adminuserv1.UpsertPermission_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	row, err := s.permissionUsecase.UpsertPermission(ctx, &usecase.UpsertPermissionReq{ID: req.GetId(), Realm: realm.String(), Description: req.Description, Type: strings.TrimSpace(req.GetType()), ParentID: req.ParentId, Route: req.GetRoute(), Icon: req.Icon, Sort: req.GetSort(), Enabled: req.Enabled, APIIDs: req.GetApiIds(), OperatorID: operator})
	if err != nil {
		return nil, err
	}
	return &adminuserv1.UpsertPermission_Resp{Row: s.permissionToProto(row)}, nil
}

func (s *AdminRbacService) DeletePermission(ctx context.Context, req *adminuserv1.DeletePermission_Req) (*adminuserv1.DeletePermission_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	return &adminuserv1.DeletePermission_Resp{}, s.permissionUsecase.DeletePermission(ctx, &usecase.DeletePermissionReq{ID: req.GetId(), Realm: realm.String(), OperatorID: operator})
}

func (s *AdminRbacService) permissionToProto(row *model.RbacPermission) *adminuserv1.Permission {
	if row == nil {
		return nil
	}
	resp := &adminuserv1.Permission{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), Description: row.Description, Type: row.Type, ParentId: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: row.Sort, Enabled: row.Enabled, ApiIds: row.APIIDs, CreatedBy: s.accountReferenceToProto(row.CreatedBy), UpdatedBy: s.accountReferenceToProto(row.UpdatedBy)}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	for _, child := range row.Children {
		resp.Children = append(resp.Children, s.permissionToProto(child))
	}
	return resp
}
