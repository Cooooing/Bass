package rpc

import (
	"context"
	"strings"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	userenum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
)

var _ contractrpc.RbacPermissionRepo = (*RbacPermissionRepo)(nil)

type RbacPermissionRepo struct {
	userClient *rpc.UserClient
}

func NewRbacPermissionRepo(userClient *rpc.UserClient) contractrpc.RbacPermissionRepo {
	return &RbacPermissionRepo{userClient: userClient}
}

func (r *RbacPermissionRepo) PagePermissions(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PagePermissionsReq) (*model.RbacPermissionPage, error) {
	request := &userv1.PagePermissions_Req{Page: page.ToProto(), Keyword: req.Keyword}
	if req.Type != nil {
		value, ok := r.enumPermissionType(*req.Type)
		if !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		request.Type = &value
	}
	resp, err := r.userClient.RbacPermission.PagePermissions(ctx, request)
	if err != nil {
		return nil, err
	}
	result := &model.RbacPermissionPage{Rows: make([]*model.RbacPermission, 0, len(resp.GetRows()))}
	for _, row := range resp.GetRows() {
		result.Rows = append(result.Rows, r.permissionFromUser(row))
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacPermissionRepo) UpsertPermission(ctx context.Context, req *contractrpc.UpsertPermissionReq) (*model.RbacPermission, error) {
	permissionType, ok := r.enumPermissionType(req.Type)
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	resp, err := r.userClient.RbacPermission.UpsertPermission(ctx, &userv1.UpsertPermission_Req{Id: req.ID, Code: req.Code, Name: req.Name, Type: permissionType, ParentId: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: req.Enabled, ApiIds: req.APIIDs, OperatorId: req.OperatorID})
	if err != nil {
		return nil, err
	}
	return r.permissionFromUser(resp.GetRow()), nil
}

func (r *RbacPermissionRepo) DeletePermission(ctx context.Context, req *contractrpc.DeletePermissionReq) error {
	_, err := r.userClient.RbacPermission.DeletePermission(ctx, &userv1.DeletePermission_Req{Id: req.ID, OperatorId: req.OperatorID})
	return err
}

func (r *RbacPermissionRepo) permissionFromUser(row *userv1.RbacPermission) *model.RbacPermission {
	if row == nil {
		return nil
	}
	result := &model.RbacPermission{ID: row.GetId(), Code: row.GetCode(), Name: row.GetName(), Type: strings.TrimPrefix(strings.ToLower(row.GetType().String()), "rbac_permission_type_"), ParentID: row.ParentId, Route: row.Route, Icon: row.Icon, Sort: row.GetSort(), Enabled: row.GetEnabled(), APIIDs: row.GetApiIds()}
	if row.GetCreatedAt() != nil {
		result.CreatedAt = new(row.GetCreatedAt().AsTime())
	}
	if row.GetUpdatedAt() != nil {
		result.UpdatedAt = new(row.GetUpdatedAt().AsTime())
	}
	return result
}

func (r *RbacPermissionRepo) enumPermissionType(value string) (userenum.RbacPermissionType, bool) {
	switch value {
	case "root_menu":
		return userenum.RbacPermissionType_RBAC_PERMISSION_TYPE_ROOT_MENU, true
	case "menu":
		return userenum.RbacPermissionType_RBAC_PERMISSION_TYPE_MENU, true
	case "button":
		return userenum.RbacPermissionType_RBAC_PERMISSION_TYPE_BUTTON, true
	default:
		return userenum.RbacPermissionType_RBAC_PERMISSION_TYPE_UNSPECIFIED, false
	}
}
