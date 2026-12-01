package usecase

import (
	"context"
	"strings"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"
)

type RbacRoleUsecase struct {
	accountRepo     contractrpc.RbacAccountRepo
	roleRepo        contractrpc.RbacRoleRepo
	rootAccountName string
	rootRoleName    string
}

type UpsertRoleReq struct {
	ID          int64
	Name        string
	Description string
	Enabled     bool
	OperatorID  int64
}

type GetRoleReq struct{ ID int64 }
type PageRolesReq struct{ Keyword string }
type PageAccountRolesReq struct{ UserID int64 }
type DeleteRoleReq struct {
	ID         int64
	OperatorID int64
}
type SetRolePermissionsReq struct {
	RoleID        int64
	PermissionIDs []int64
	OperatorID    int64
}
type GrantRoleReq struct {
	UserID     int64
	RoleID     int64
	OperatorID int64
}
type RevokeRoleReq struct {
	UserID     int64
	RoleID     int64
	OperatorID int64
}

func NewRbacRoleUsecase(accountRepo contractrpc.RbacAccountRepo, roleRepo contractrpc.RbacRoleRepo, c *config.Bootstrap) *RbacRoleUsecase {
	return &RbacRoleUsecase{accountRepo: accountRepo, roleRepo: roleRepo, rootAccountName: c.GetBusiness().GetAuthorization().GetRootAccount().GetUsername(), rootRoleName: c.GetBusiness().GetAuthorization().GetRootRole().GetName()}
}

func (u *RbacRoleUsecase) PageRoles(ctx context.Context, page *commonmodel.PageReq, req *PageRolesReq) (*model.RbacRolePage, error) {
	return u.roleRepo.PageRoles(ctx, page, &contractrpc.PageRolesReq{Keyword: req.Keyword})
}

func (u *RbacRoleUsecase) PageAccountRoles(ctx context.Context, page *commonmodel.PageReq, req *PageAccountRolesReq) (*model.RbacRolePage, error) {
	return u.roleRepo.PageAccountRoles(ctx, page, &contractrpc.PageAccountRolesReq{UserID: req.UserID})
}

func (u *RbacRoleUsecase) UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error) {
	if req.ID != 0 {
		if err := u.ensureMutableRole(ctx, req.ID); err != nil {
			return nil, err
		}
	}
	return u.roleRepo.UpsertRole(ctx, &contractrpc.UpsertRoleReq{ID: req.ID, Name: req.Name, Description: req.Description, Enabled: req.Enabled, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) DeleteRole(ctx context.Context, req *DeleteRoleReq) error {
	if err := u.ensureMutableRole(ctx, req.ID); err != nil {
		return err
	}
	return u.roleRepo.DeleteRole(ctx, &contractrpc.DeleteRoleReq{ID: req.ID, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error {
	if err := u.ensureMutableRole(ctx, req.RoleID); err != nil {
		return err
	}
	return u.roleRepo.SetRolePermissions(ctx, &contractrpc.SetRolePermissionsReq{RoleID: req.RoleID, PermissionIDs: req.PermissionIDs, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) GrantRole(ctx context.Context, req *GrantRoleReq) error {
	if err := u.ensureMutableAccount(ctx, req.UserID); err != nil {
		return err
	}
	if err := u.ensureMutableRole(ctx, req.RoleID); err != nil {
		return err
	}
	return u.roleRepo.GrantRole(ctx, &contractrpc.GrantRoleReq{UserID: req.UserID, RoleID: req.RoleID, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) RevokeRole(ctx context.Context, req *RevokeRoleReq) error {
	if err := u.ensureMutableAccount(ctx, req.UserID); err != nil {
		return err
	}
	if err := u.ensureMutableRole(ctx, req.RoleID); err != nil {
		return err
	}
	return u.roleRepo.RevokeRole(ctx, &contractrpc.RevokeRoleReq{UserID: req.UserID, RoleID: req.RoleID, OperatorID: req.OperatorID})
}

func (u *RbacRoleUsecase) ensureMutableAccount(ctx context.Context, userID int64) error {
	account, err := u.accountRepo.GetAccount(ctx, &contractrpc.GetAccountReq{UserID: userID})
	if err != nil || account == nil || strings.EqualFold(account.Name, u.rootAccountName) {
		return u.invalid()
	}
	return nil
}

func (u *RbacRoleUsecase) ensureMutableRole(ctx context.Context, roleID int64) error {
	role, err := u.roleRepo.GetRole(ctx, &contractrpc.GetRoleReq{ID: roleID})
	if err != nil || role == nil || role.Name == u.rootRoleName {
		return u.invalid()
	}
	return nil
}

func (u *RbacRoleUsecase) invalid() error {
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
}
