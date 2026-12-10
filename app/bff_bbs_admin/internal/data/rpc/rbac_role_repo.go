package rpc

import (
	"context"
	"time"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"

	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ contractrpc.RbacRoleRepo = (*RbacRoleRepo)(nil)

type RbacRoleRepo struct {
	userClient *rpc.UserClient
}

func NewRbacRoleRepo(userClient *rpc.UserClient) contractrpc.RbacRoleRepo {
	return &RbacRoleRepo{userClient: userClient}
}

func (r *RbacRoleRepo) ExistRole(ctx context.Context, req *contractrpc.ExistRoleReq) (bool, *time.Time, error) {
	name := req.Name
	userID := req.UserID
	enabled := req.Enabled
	resp, err := r.userClient.RbacRole.ExistRole(ctx, &userv1.ExistRole_Req{
		Realm:   commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)),
		Name:    &name,
		UserId:  &userID,
		Enabled: &enabled,
	})
	if err != nil {
		return false, nil, err
	}
	var expiresAt *time.Time
	if resp.GetExpiresAt() != nil {
		value := resp.GetExpiresAt().AsTime()
		expiresAt = &value
	}
	return resp.GetExists(), expiresAt, nil
}

func (r *RbacRoleRepo) GetRole(ctx context.Context, req *contractrpc.GetRoleReq) (*model.RbacRole, error) {
	resp, err := r.userClient.RbacRole.GetRole(ctx, &userv1.GetRole_Req{Id: req.ID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm))})
	if err != nil {
		return nil, err
	}
	return r.roleFromUser(resp.GetRow()), nil
}

func (r *RbacRoleRepo) MapRoles(ctx context.Context, req *contractrpc.MapRolesReq) (map[int64]*model.RbacRole, error) {
	resp, err := r.userClient.RbacRole.MapRoles(ctx, &userv1.MapRoles_Req{Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Ids: req.IDs})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RbacRole, len(resp.GetRows()))
	for _, row := range resp.GetRows() {
		role := r.roleFromUser(row)
		if role != nil {
			result[role.ID] = role
		}
	}
	return result, nil
}

func (r *RbacRoleRepo) PageRoles(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageRolesReq) (*model.RbacRolePage, error) {
	resp, err := r.userClient.RbacRole.PageRoles(ctx, &userv1.PageRoles_Req{Page: page.ToProto(), Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Name: req.Name, Enabled: req.Enabled})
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

func (r *RbacRoleRepo) PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageAccountRolesReq) (*model.RbacAccountRolePage, error) {
	resp, err := r.userClient.RbacRole.PageUserRoles(ctx, &userv1.PageUserRoles_Req{UserId: req.UserID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Page: page.ToProto()})
	if err != nil {
		return nil, err
	}
	result := &model.RbacAccountRolePage{Rows: make([]*model.RbacAccountRole, 0, len(resp.GetRows()))}
	for _, row := range resp.GetRows() {
		result.Rows = append(result.Rows, r.accountRoleFromUser(row))
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacRoleRepo) UpsertRole(ctx context.Context, req *contractrpc.UpsertRoleReq) (*model.RbacRole, error) {
	resp, err := r.userClient.RbacRole.UpsertRole(ctx, &userv1.UpsertRole_Req{Id: req.ID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Name: req.Name, Description: req.Description, Enabled: req.Enabled, OperatorId: req.OperatorID})
	if err != nil {
		return nil, err
	}
	return r.roleFromUser(resp.GetRow()), nil
}

func (r *RbacRoleRepo) DeleteRole(ctx context.Context, req *contractrpc.DeleteRoleReq) error {
	_, err := r.userClient.RbacRole.DeleteRole(ctx, &userv1.DeleteRole_Req{Id: req.ID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), OperatorId: req.OperatorID})
	return err
}

func (r *RbacRoleRepo) SetRolePermissions(ctx context.Context, req *contractrpc.SetRolePermissionsReq) error {
	_, err := r.userClient.RbacRole.SetRolePermissions(ctx, &userv1.SetRolePermissions_Req{RoleId: req.RoleID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), PermissionIds: req.PermissionIDs, OperatorId: req.OperatorID})
	return err
}

func (r *RbacRoleRepo) SetAccountRoles(ctx context.Context, req *contractrpc.SetAccountRolesReq) error {
	assignments := make([]*userv1.SetUserRoles_Req_Assignment, 0, len(req.Assignments))
	for _, assignment := range req.Assignments {
		item := &userv1.SetUserRoles_Req_Assignment{RoleId: assignment.RoleID}
		if assignment.ExpiresAt != nil {
			item.ExpiresAt = timestamppb.New(*assignment.ExpiresAt)
		}
		assignments = append(assignments, item)
	}
	_, err := r.userClient.RbacRole.SetUserRoles(ctx, &userv1.SetUserRoles_Req{UserId: req.UserID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Assignments: assignments, OperatorId: req.OperatorID})
	return err
}

func (r *RbacRoleRepo) GrantRole(ctx context.Context, req *contractrpc.GrantRoleReq) error {
	_, err := r.userClient.RbacRole.GrantRole(ctx, &userv1.GrantRole_Req{UserId: req.UserID, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), RoleId: req.RoleID, OperatorId: req.OperatorID})
	return err
}

func (r *RbacRoleRepo) roleFromUser(row *userv1.RbacRole) *model.RbacRole {
	if row == nil {
		return nil
	}
	realm, _ := commonenum.LoginRealmMap.ToEnum(row.GetRealm())
	result := &model.RbacRole{ID: row.GetId(), Realm: realm, Name: row.GetName(), Description: row.GetDescription(), Enabled: row.GetEnabled(), PermissionIDs: row.GetPermissionIds()}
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
	return result
}

func (r *RbacRoleRepo) accountRoleFromUser(row *userv1.RbacUserRole) *model.RbacAccountRole {
	if row == nil {
		return nil
	}
	result := &model.RbacAccountRole{Role: r.roleFromUser(row.GetRole())}
	if row.GetGrantedBy() != 0 {
		result.GrantedBy = &model.RbacAccountReference{ID: row.GetGrantedBy()}
	}
	if row.GetExpiresAt() != nil {
		value := row.GetExpiresAt().AsTime()
		result.ExpiresAt = &value
	}
	if row.GetCreatedAt() != nil {
		value := row.GetCreatedAt().AsTime()
		result.CreatedAt = &value
	}
	if row.GetUpdatedAt() != nil {
		value := row.GetUpdatedAt().AsTime()
		result.UpdatedAt = &value
	}
	return result
}
