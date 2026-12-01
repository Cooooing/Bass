package rpc

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"
)

var _ contractrpc.RbacRoleRepo = (*RbacRoleRepo)(nil)

type RbacRoleRepo struct {
	config     *config.Bootstrap
	userClient *rpc.UserClient
}

func NewRbacRoleRepo(config *config.Bootstrap, userClient *rpc.UserClient) contractrpc.RbacRoleRepo {
	return &RbacRoleRepo{config: config, userClient: userClient}
}

func (r *RbacRoleRepo) EnsureRoot(ctx context.Context, req *contractrpc.EnsureRootReq) error {
	_, err := r.userClient.RbacRole.EnsureRoot(ctx, &userv1.EnsureRoot_Req{Username: req.Username, Password: req.Password, RoleName: req.RoleName})
	return err
}

func (r *RbacRoleRepo) GetRole(ctx context.Context, req *contractrpc.GetRoleReq) (*model.RbacRole, error) {
	resp, err := r.userClient.RbacRole.GetRole(ctx, &userv1.GetRole_Req{Id: req.ID})
	if err != nil {
		return nil, err
	}
	return r.roleFromUser(resp.GetRow()), nil
}

func (r *RbacRoleRepo) PageRoles(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageRolesReq) (*model.RbacRolePage, error) {
	resp, err := r.userClient.RbacRole.PageRoles(ctx, &userv1.PageRoles_Req{Page: page.ToProto(), Keyword: req.Keyword})
	if err != nil {
		return nil, err
	}
	result := &model.RbacRolePage{Rows: make([]*model.RbacRole, 0, len(resp.GetRows()))}
	for _, row := range resp.GetRows() {
		result.Rows = append(result.Rows, r.roleFromUser(row))
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacRoleRepo) PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageAccountRolesReq) (*model.RbacRolePage, error) {
	resp, err := r.userClient.RbacRole.PageUserRoles(ctx, &userv1.PageUserRoles_Req{UserId: req.UserID, Page: page.ToProto()})
	if err != nil {
		return nil, err
	}
	result := &model.RbacRolePage{Rows: make([]*model.RbacRole, 0, len(resp.GetRows()))}
	for _, row := range resp.GetRows() {
		result.Rows = append(result.Rows, r.roleFromUser(row))
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacRoleRepo) UpsertRole(ctx context.Context, req *contractrpc.UpsertRoleReq) (*model.RbacRole, error) {
	resp, err := r.userClient.RbacRole.UpsertRole(ctx, &userv1.UpsertRole_Req{Id: req.ID, Name: req.Name, Description: req.Description, Enabled: req.Enabled, OperatorId: req.OperatorID, RootRoleName: r.rootRoleName()})
	if err != nil {
		return nil, err
	}
	return r.roleFromUser(resp.GetRow()), nil
}

func (r *RbacRoleRepo) DeleteRole(ctx context.Context, req *contractrpc.DeleteRoleReq) error {
	_, err := r.userClient.RbacRole.DeleteRole(ctx, &userv1.DeleteRole_Req{Id: req.ID, OperatorId: req.OperatorID, RootRoleName: r.rootRoleName()})
	return err
}

func (r *RbacRoleRepo) SetRolePermissions(ctx context.Context, req *contractrpc.SetRolePermissionsReq) error {
	_, err := r.userClient.RbacRole.SetRolePermissions(ctx, &userv1.SetRolePermissions_Req{RoleId: req.RoleID, PermissionIds: req.PermissionIDs, OperatorId: req.OperatorID, RootRoleName: r.rootRoleName()})
	return err
}

func (r *RbacRoleRepo) GrantRole(ctx context.Context, req *contractrpc.GrantRoleReq) error {
	_, err := r.userClient.RbacRole.GrantRole(ctx, &userv1.GrantRole_Req{UserId: req.UserID, RoleId: req.RoleID, OperatorId: req.OperatorID, RootRoleName: r.rootRoleName()})
	return err
}

func (r *RbacRoleRepo) RevokeRole(ctx context.Context, req *contractrpc.RevokeRoleReq) error {
	_, err := r.userClient.RbacRole.RevokeRole(ctx, &userv1.RevokeRole_Req{UserId: req.UserID, RoleId: req.RoleID, OperatorId: req.OperatorID, RootRoleName: r.rootRoleName()})
	return err
}

func (r *RbacRoleRepo) rootRoleName() string {
	return r.config.GetBusiness().GetAuthorization().GetRootRole().GetName()
}

func (r *RbacRoleRepo) roleFromUser(row *userv1.RbacRole) *model.RbacRole {
	if row == nil {
		return nil
	}
	result := &model.RbacRole{ID: row.GetId(), Name: row.GetName(), Description: row.GetDescription(), Enabled: row.GetEnabled(), PermissionIDs: row.GetPermissionIds()}
	if row.GetCreatedAt() != nil {
		result.CreatedAt = new(row.GetCreatedAt().AsTime())
	}
	if row.GetUpdatedAt() != nil {
		result.UpdatedAt = new(row.GetUpdatedAt().AsTime())
	}
	return result
}
