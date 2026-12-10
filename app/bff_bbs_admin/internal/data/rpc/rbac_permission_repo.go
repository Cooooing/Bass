package rpc

import (
	"context"
	"strings"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	commonenum "common/pkg/enum"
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
	request := &userv1.PagePermissions_Req{Page: page.ToProto(), Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Route: req.Route, Enabled: req.Enabled}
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
	if err = r.enrichPermissionOperators(ctx, result.Rows); err != nil {
		return nil, err
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacPermissionRepo) enrichPermissionOperators(ctx context.Context, rows []*model.RbacPermission) error {
	ids := r.permissionOperatorIDs(rows)
	if len(ids) == 0 {
		return nil
	}
	response, err := r.userClient.Account.MapAccounts(ctx, &userv1.MapAccounts_Req{Query: &userv1.MapAccounts_Req_AccountQuery{UserIds: ids}})
	if err != nil {
		return err
	}
	r.applyPermissionOperatorDetails(rows, response.GetAccounts())
	return nil
}

func (r *RbacPermissionRepo) permissionOperatorIDs(rows []*model.RbacPermission) []int64 {
	ids := make([]int64, 0, len(rows)*6)
	for _, row := range rows {
		ids = append(ids, r.permissionOperatorID(row)...)
		for _, menu := range row.Children {
			ids = append(ids, r.permissionOperatorID(menu)...)
			for _, button := range menu.Children {
				ids = append(ids, r.permissionOperatorID(button)...)
			}
		}
	}
	return ids
}

func (r *RbacPermissionRepo) permissionOperatorID(row *model.RbacPermission) []int64 {
	ids := make([]int64, 0, 2)
	if row.CreatedBy != nil {
		ids = append(ids, row.CreatedBy.ID)
	}
	if row.UpdatedBy != nil {
		ids = append(ids, row.UpdatedBy.ID)
	}
	return ids
}

func (r *RbacPermissionRepo) applyPermissionOperatorDetails(rows []*model.RbacPermission, accounts map[int64]*userv1.AccountInfo) {
	for _, row := range rows {
		r.enrichPermissionOperator(row, accounts)
		for _, menu := range row.Children {
			r.enrichPermissionOperator(menu, accounts)
			for _, button := range menu.Children {
				r.enrichPermissionOperator(button, accounts)
			}
		}
	}
}

func (r *RbacPermissionRepo) enrichPermissionOperator(row *model.RbacPermission, accounts map[int64]*userv1.AccountInfo) {
	if row.CreatedBy != nil {
		if account := accounts[row.CreatedBy.ID]; account != nil && account.GetBasic() != nil {
			row.CreatedBy.Name = account.GetBasic().GetName()
			row.CreatedBy.Nickname = account.GetBasic().Nickname
		}
	}
	if row.UpdatedBy != nil {
		if account := accounts[row.UpdatedBy.ID]; account != nil && account.GetBasic() != nil {
			row.UpdatedBy.Name = account.GetBasic().GetName()
			row.UpdatedBy.Nickname = account.GetBasic().Nickname
		}
	}
}

func (r *RbacPermissionRepo) UpsertPermission(ctx context.Context, req *contractrpc.UpsertPermissionReq) (*model.RbacPermission, error) {
	permissionType, ok := r.enumPermissionType(req.Type)
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	resp, err := r.userClient.RbacPermission.UpsertPermission(ctx, &userv1.UpsertPermission_Req{Id: req.ID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Description: req.Description, Type: permissionType, ParentId: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: req.Enabled, ApiIds: req.APIIDs, OperatorId: req.OperatorID})
	if err != nil {
		return nil, err
	}
	return r.permissionFromUser(resp.GetRow()), nil
}

func (r *RbacPermissionRepo) DeletePermission(ctx context.Context, req *contractrpc.DeletePermissionReq) error {
	_, err := r.userClient.RbacPermission.DeletePermission(ctx, &userv1.DeletePermission_Req{Id: req.ID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), OperatorId: req.OperatorID})
	return err
}

func (r *RbacPermissionRepo) permissionFromUser(row *userv1.RbacPermission) *model.RbacPermission {
	if row == nil {
		return nil
	}
	realm, _ := commonenum.LoginRealmMap.ToEnum(row.GetRealm())
	result := &model.RbacPermission{ID: row.GetId(), Realm: realm, Description: row.Description, Type: strings.TrimPrefix(strings.ToLower(row.GetType().String()), "rbac_permission_type_"), ParentID: row.ParentId, Route: row.GetRoute(), Icon: row.Icon, Sort: row.GetSort(), Enabled: row.GetEnabled(), APIIDs: row.GetApiIds()}
	if row.CreatedBy != nil {
		result.CreatedBy = &model.RbacAccountReference{ID: row.GetCreatedBy()}
	}
	if row.UpdatedBy != nil {
		result.UpdatedBy = &model.RbacAccountReference{ID: row.GetUpdatedBy()}
	}
	if row.GetCreatedAt() != nil {
		result.CreatedAt = new(row.GetCreatedAt().AsTime())
	}
	if row.GetUpdatedAt() != nil {
		result.UpdatedAt = new(row.GetUpdatedAt().AsTime())
	}
	for _, child := range row.GetChildren() {
		result.Children = append(result.Children, r.permissionFromUser(child))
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
