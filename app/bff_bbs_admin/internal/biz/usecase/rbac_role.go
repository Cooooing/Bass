package usecase

import (
	"context"
	"strings"
	"time"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"
)

type RbacRoleUsecase struct {
	accountRepo     contractrpc.RbacAccountRepo
	roleRepo        contractrpc.RbacRoleRepo
	authorization   *AuthorizationUsecase
	rootAccountName string
	rootRoleName    string
}

type UpsertRoleReq struct {
	ID          int64
	Realm       string
	Name        string
	Description string
	Enabled     *bool
	OperatorID  int64
}

type GetRoleReq struct {
	ID    int64
	Realm string
}
type PageRolesReq struct {
	Realm   string
	Name    *string
	Enabled *bool
}
type PageAccountRolesReq struct {
	UserID int64
	Realm  string
}
type DeleteRoleReq struct {
	ID         int64
	Realm      string
	OperatorID int64
}
type SetRolePermissionsReq struct {
	RoleID        int64
	Realm         string
	PermissionIDs []int64
	OperatorID    int64
}
type SetAccountRolesReq struct {
	UserID      int64
	Realm       string
	Assignments []AccountRoleAssignment
	OperatorID  int64
}

type AccountRoleAssignment struct {
	RoleID    int64
	ExpiresAt *time.Time
}

func NewRbacRoleUsecase(accountRepo contractrpc.RbacAccountRepo, roleRepo contractrpc.RbacRoleRepo, authorization *AuthorizationUsecase, c *config.Bootstrap) *RbacRoleUsecase {
	rootAccountName := strings.ToLower(strings.TrimSpace(c.GetBusiness().GetAuthorization().GetRootAccount().GetUsername()))
	rootRoleName := strings.ToLower(strings.TrimSpace(c.GetBusiness().GetAuthorization().GetRootRole().GetName()))
	return &RbacRoleUsecase{accountRepo: accountRepo, roleRepo: roleRepo, authorization: authorization, rootAccountName: rootAccountName, rootRoleName: rootRoleName}
}

func (u *RbacRoleUsecase) PageRoles(ctx context.Context, page *commonmodel.PageReq, req *PageRolesReq) (*model.RbacRolePage, error) {
	result, err := u.roleRepo.PageRoles(ctx, page, &contractrpc.PageRolesReq{Realm: req.Realm, Name: req.Name, Enabled: req.Enabled})
	if err != nil {
		return nil, err
	}
	return result, u.enrichRoles(ctx, result.Rows)
}

func (u *RbacRoleUsecase) PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *PageAccountRolesReq) (*model.RbacAccountRolePage, error) {
	result, err := u.roleRepo.PageAccountRoles(ctx, page, &contractrpc.PageAccountRolesReq{UserID: req.UserID, Realm: req.Realm})
	if err != nil {
		return nil, err
	}
	roles := make([]*model.RbacRole, 0, len(result.Rows))
	for _, row := range result.Rows {
		roles = append(roles, row.Role)
	}
	if err = u.enrichRoles(ctx, roles); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(result.Rows))
	for _, row := range result.Rows {
		if row.GrantedBy != nil {
			ids = append(ids, row.GrantedBy.ID)
		}
	}
	accounts, err := u.accountRepo.MapAccounts(ctx, &contractrpc.MapAccountsReq{UserIDs: ids})
	if err != nil {
		return nil, err
	}
	for _, row := range result.Rows {
		row.GrantedBy = u.accountReference(row.GrantedBy, accounts)
	}
	return result, nil
}

func (u *RbacRoleUsecase) UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error) {
	if req.Realm == commonenum.LoginRealmBBSAdmin.String() && u.rootRoleName != "" && strings.EqualFold(strings.TrimSpace(req.Name), u.rootRoleName) {
		return nil, u.invalid()
	}
	if req.ID != 0 {
		if err := u.ensureMutableRole(ctx, req.ID, req.Realm); err != nil {
			return nil, err
		}
	}
	return u.roleRepo.UpsertRole(ctx, &contractrpc.UpsertRoleReq{ID: req.ID, Realm: req.Realm, Name: req.Name, Description: req.Description, Enabled: req.Enabled, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) DeleteRole(ctx context.Context, req *DeleteRoleReq) error {
	if err := u.ensureMutableRole(ctx, req.ID, req.Realm); err != nil {
		return err
	}
	return u.roleRepo.DeleteRole(ctx, &contractrpc.DeleteRoleReq{ID: req.ID, Realm: req.Realm, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error {
	if err := u.ensureMutableRole(ctx, req.RoleID, req.Realm); err != nil {
		return err
	}
	return u.roleRepo.SetRolePermissions(ctx, &contractrpc.SetRolePermissionsReq{RoleID: req.RoleID, Realm: req.Realm, PermissionIDs: req.PermissionIDs, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) SetAccountRoles(ctx context.Context, req *SetAccountRolesReq) error {
	if err := u.ensureMutableAccount(ctx, req.UserID); err != nil {
		return err
	}
	roleIDs := make([]int64, 0, len(req.Assignments))
	for _, assignment := range req.Assignments {
		roleIDs = append(roleIDs, assignment.RoleID)
	}
	roles, err := u.roleRepo.MapRoles(ctx, &contractrpc.MapRolesReq{IDs: roleIDs, Realm: req.Realm})
	if err != nil {
		return err
	}
	for _, assignment := range req.Assignments {
		role := roles[assignment.RoleID]
		if role == nil {
			return u.invalid()
		}
	}
	assignments := make([]contractrpc.AccountRoleAssignment, 0, len(req.Assignments))
	for _, assignment := range req.Assignments {
		assignments = append(assignments, contractrpc.AccountRoleAssignment{RoleID: assignment.RoleID, ExpiresAt: assignment.ExpiresAt})
	}
	if err := u.roleRepo.SetAccountRoles(ctx, &contractrpc.SetAccountRolesReq{UserID: req.UserID, Realm: req.Realm, Assignments: assignments, OperatorID: req.OperatorID}); err != nil {
		return err
	}
	if req.Realm == commonenum.LoginRealmBBSAdmin.String() {
		u.authorization.InvalidateRootRole(ctx, u.rootRoleName, req.UserID)
	}
	return nil
}

func (u *RbacRoleUsecase) ensureMutableAccount(ctx context.Context, userID int64) error {
	account, err := u.accountRepo.GetAccount(ctx, &contractrpc.GetAccountReq{UserID: userID})
	if err != nil {
		return err
	}
	if account == nil || strings.ToLower(strings.TrimSpace(account.Name)) == u.rootAccountName {
		return u.invalid()
	}
	return nil
}

func (u *RbacRoleUsecase) ensureMutableRole(ctx context.Context, roleID int64, realm string) error {
	role, err := u.roleRepo.GetRole(ctx, &contractrpc.GetRoleReq{ID: roleID, Realm: realm})
	if err != nil {
		return err
	}
	if role == nil || (realm == commonenum.LoginRealmBBSAdmin.String() && strings.EqualFold(strings.TrimSpace(role.Name), u.rootRoleName)) {
		return u.invalid()
	}
	return nil
}

func (u *RbacRoleUsecase) enrichRoles(ctx context.Context, rows []*model.RbacRole) error {
	ids := make([]int64, 0, len(rows)*2)
	for _, row := range rows {
		if row.CreatedBy != nil {
			ids = append(ids, row.CreatedBy.ID)
		}
		if row.UpdatedBy != nil {
			ids = append(ids, row.UpdatedBy.ID)
		}
	}
	accounts, err := u.accountRepo.MapAccounts(ctx, &contractrpc.MapAccountsReq{UserIDs: ids})
	if err != nil {
		return err
	}
	for _, row := range rows {
		row.CreatedBy = u.accountReference(row.CreatedBy, accounts)
		row.UpdatedBy = u.accountReference(row.UpdatedBy, accounts)
	}
	return nil
}

func (u *RbacRoleUsecase) accountReference(value *model.RbacAccountReference, accounts map[int64]*model.RbacAccount) *model.RbacAccountReference {
	if value == nil {
		return nil
	}
	account := accounts[value.ID]
	if account == nil {
		return value
	}
	return &model.RbacAccountReference{ID: account.ID, Name: account.Name, Nickname: account.Nickname}
}

func (u *RbacRoleUsecase) invalid() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
}
