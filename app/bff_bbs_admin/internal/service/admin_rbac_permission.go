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

func (s *AdminRbacService) PagePermissions(ctx context.Context, req *adminv1.PagePermissions_Req) (*adminv1.PagePermissions_Resp, error) {
	result, err := s.permissionUsecase.PagePermissions(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PagePermissionsReq{Keyword: strings.TrimSpace(req.GetKeyword()), Type: req.Type})
	if err != nil {
		return nil, err
	}
	resp := &adminv1.PagePermissions_Resp{Rows: make([]*adminv1.Permission, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.permissionToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) UpsertPermission(ctx context.Context, req *adminv1.UpsertPermission_Req) (*adminv1.UpsertPermission_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := s.permissionUsecase.UpsertPermission(ctx, &usecase.UpsertPermissionReq{ID: req.GetId(), Code: strings.TrimSpace(req.GetCode()), Name: strings.TrimSpace(req.GetName()), Type: strings.TrimSpace(req.GetType()), ParentID: req.ParentId, Route: req.Route, Icon: req.Icon, Sort: req.GetSort(), Enabled: req.GetEnabled(), APIIDs: req.GetApiIds(), OperatorID: operator})
	if err != nil {
		return nil, err
	}
	return &adminv1.UpsertPermission_Resp{Row: s.permissionToProto(row)}, nil
}

func (s *AdminRbacService) DeletePermission(ctx context.Context, req *adminv1.DeletePermission_Req) (*adminv1.DeletePermission_Resp, error) {
	operator, err := s.operator(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &adminv1.DeletePermission_Resp{}, s.permissionUsecase.DeletePermission(ctx, &usecase.DeletePermissionReq{ID: req.GetId(), OperatorID: operator})
}

func (s *AdminRbacService) permissionToProto(row *model.RbacPermission) *adminv1.Permission {
	if row == nil {
		return nil
	}
	resp := &adminv1.Permission{Id: row.ID, Code: row.Code, Name: row.Name, Type: row.Type, ParentId: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: row.Sort, Enabled: row.Enabled, ApiIds: row.APIIDs}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}
