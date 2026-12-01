package usecase

import (
	"context"
	"strings"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"common/pkg/util/str"
	cerrors "common/proto/gen/common/errors/v1"

	"user/internal/biz/model"
)

type RbacRoleUsecase struct {
	tx             utilent.TxFunc
	accountRepo    contractrepository.AccountRepo
	roleRepo       contractrepository.RbacRoleRepo
	permissionRepo contractrepository.RbacPermissionRepo
	authCacheRepo  contractcache.AuthCacheRepo
}

func NewRbacRoleUsecase(tx utilent.TxFunc, accountRepo contractrepository.AccountRepo, roleRepo contractrepository.RbacRoleRepo, permissionRepo contractrepository.RbacPermissionRepo, authCacheRepo contractcache.AuthCacheRepo) *RbacRoleUsecase {
	return &RbacRoleUsecase{tx: tx, accountRepo: accountRepo, roleRepo: roleRepo, permissionRepo: permissionRepo, authCacheRepo: authCacheRepo}
}

type EnsureRootReq struct {
	Username string
	Password string
	RoleName string
}

type GetRoleReq struct{ RoleID int64 }

type PageRolesReq struct {
	Page    *commonmodel.PageReq
	Keyword string
}

type PageUserRolesReq struct {
	UserID int64
	Page   *commonmodel.PageReq
}

type UpsertRoleReq struct {
	Row          *model.RbacRole
	OperatorID   int64
	RootRoleName string
}

type DeleteRoleReq struct {
	RoleID       int64
	RootRoleName string
}

type SetRolePermissionsReq struct {
	RoleID        int64
	PermissionIDs []int64
	OperatorID    int64
	RootRoleName  string
}

type GrantRoleReq struct {
	UserID       int64
	RoleID       int64
	OperatorID   int64
	RootRoleName string
}

type RevokeRoleReq struct {
	UserID       int64
	RoleID       int64
	RootRoleName string
}

func (u *RbacRoleUsecase) EnsureRoot(ctx context.Context, req *EnsureRootReq) (int64, int64, error) {
	if req == nil || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.RoleName) == "" {
		return 0, 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var userID int64
	var roleID int64
	err := u.tx(ctx, func(txCtx context.Context) error {
		role, err := u.ensureRootRole(txCtx, req)
		if err != nil {
			return err
		}
		roleID = role.ID
		root, err := u.ensureRootAccount(txCtx, req)
		if err != nil {
			return err
		}
		if err := u.roleRepo.GrantRole(txCtx, &contractrepository.RbacRoleGrantReq{UserID: root.ID, RoleID: role.ID, GrantedBy: root.ID}); err != nil {
			return err
		}
		userID = root.ID
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	_ = u.authCacheRepo.DeleteAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, userID)
	return userID, roleID, nil
}

func (u *RbacRoleUsecase) ensureRootRole(ctx context.Context, req *EnsureRootReq) (*model.RbacRole, error) {
	roleName := strings.TrimSpace(req.RoleName)
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, Name: &roleName})
	if err != nil {
		return nil, err
	}
	if role == nil {
		return u.roleRepo.Create(ctx, &model.RbacRole{Realm: commonenum.LoginRealmBBSAdmin, Name: roleName, Enabled: true})
	}
	return role, nil
}

func (u *RbacRoleUsecase) ensureRootAccount(ctx context.Context, req *EnsureRootReq) (*model.Account, error) {
	configured, err := u.accountByName(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		return nil, err
	}
	if configured == nil {
		return u.createRootAccount(ctx, req)
	}
	return configured, nil
}

func (u *RbacRoleUsecase) createRootAccount(ctx context.Context, req *EnsureRootReq) (*model.Account, error) {
	if strings.TrimSpace(req.Password) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	hash, err := str.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	return u.accountRepo.Create(ctx, &model.Account{Name: strings.TrimSpace(req.Username), Password: hash})
}

func (u *RbacRoleUsecase) GetRole(ctx context.Context, req *GetRoleReq) (*model.RbacRole, error) {
	if req == nil || req.RoleID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	row, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(req.RoleID)})
	if err != nil || row == nil {
		return nil, err
	}
	rows, err := u.withPermissionIDs(ctx, []*model.RbacRole{row})
	if err != nil {
		return nil, err
	}
	return rows[0], nil
}

func (u *RbacRoleUsecase) PageRoles(ctx context.Context, req *PageRolesReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	if req == nil {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	rows, result, err := u.roleRepo.Page(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, Keyword: new(req.Keyword)}, req.Page)
	if err != nil {
		return nil, nil, err
	}
	rows, err = u.withPermissionIDs(ctx, rows)
	return rows, result, err
}

func (u *RbacRoleUsecase) PageUserRoles(ctx context.Context, req *PageUserRolesReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	if req == nil || req.UserID == 0 {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	rows, result, err := u.roleRepo.Page(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, UserID: new(req.UserID)}, req.Page)
	if err != nil {
		return nil, nil, err
	}
	rows, err = u.withPermissionIDs(ctx, rows)
	return rows, result, err
}

func (u *RbacRoleUsecase) UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error) {
	if req == nil || req.Row == nil || strings.TrimSpace(req.Row.Name) == "" || req.OperatorID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	row := req.Row
	if row.ID != 0 {
		existing, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(row.ID)})
		if err != nil || existing == nil || existing.Name == strings.TrimSpace(req.RootRoleName) || existing.Name != row.Name {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	row.Realm = commonenum.LoginRealmBBSAdmin
	row.UpdatedBy = new(req.OperatorID)
	if row.ID == 0 {
		row.CreatedBy = new(req.OperatorID)
	}
	var saved *model.RbacRole
	var err error
	if row.ID == 0 {
		saved, err = u.roleRepo.Create(ctx, row)
	} else {
		saved, err = u.roleRepo.Update(ctx, row)
	}
	if err == nil {
		_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	}
	return saved, err
}

func (u *RbacRoleUsecase) DeleteRole(ctx context.Context, req *DeleteRoleReq) error {
	if req == nil || req.RoleID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(req.RoleID)})
	if err != nil || role == nil || role.Name == strings.TrimSpace(req.RootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		return u.roleRepo.DeleteByIDs(txCtx, &contractrepository.RbacRoleDeleteByIDsReq{Realm: commonenum.LoginRealmBBSAdmin, IDs: []int64{req.RoleID}})
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

func (u *RbacRoleUsecase) SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(req.RoleID)})
	if err != nil || role == nil || role.Name == strings.TrimSpace(req.RootRoleName) || req.OperatorID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.validatePermissionIDs(ctx, req.PermissionIDs); err != nil {
		return err
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		if err := u.roleRepo.ReplaceRolePermissions(txCtx, &contractrepository.RbacRoleReplacePermissionsReq{RoleID: req.RoleID, PermissionIDs: req.PermissionIDs}); err != nil {
			return err
		}
		role.UpdatedBy = new(req.OperatorID)
		_, err := u.roleRepo.Update(txCtx, role)
		return err
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

func (u *RbacRoleUsecase) GrantRole(ctx context.Context, req *GrantRoleReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(req.RoleID)})
	if err != nil || role == nil || role.Name == strings.TrimSpace(req.RootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, err = u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(req.UserID)}); err != nil {
		return err
	}
	if err = u.roleRepo.GrantRole(ctx, &contractrepository.RbacRoleGrantReq{UserID: req.UserID, RoleID: req.RoleID, GrantedBy: req.OperatorID}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, req.UserID)
	return nil
}

func (u *RbacRoleUsecase) RevokeRole(ctx context.Context, req *RevokeRoleReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(req.RoleID)})
	if err != nil || role == nil || role.Name == strings.TrimSpace(req.RootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.roleRepo.RevokeRole(ctx, &contractrepository.RbacRoleRevokeReq{UserID: req.UserID, RoleID: req.RoleID}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, req.UserID)
	return nil
}

func (u *RbacRoleUsecase) validatePermissionIDs(ctx context.Context, permissionIDs []int64) error {
	for _, permissionID := range permissionIDs {
		if permissionID == 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		permission, err := u.permissionRepo.Get(ctx, &contractrepository.RbacPermissionReq{Realm: commonenum.LoginRealmBBSAdmin, ID: new(permissionID)})
		if err != nil || permission == nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	return nil
}

func (u *RbacRoleUsecase) accountByName(ctx context.Context, name string) (*model.Account, error) {
	account, err := u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{ExactName: new(name)})
	if err == nil {
		return account, nil
	}
	if code, ok := apperror.BusinessCode(err); ok && code == cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
		return nil, nil
	}
	return nil, err
}

func (u *RbacRoleUsecase) withPermissionIDs(ctx context.Context, rows []*model.RbacRole) ([]*model.RbacRole, error) {
	for _, row := range rows {
		if row == nil {
			continue
		}
		permissionIDs, err := u.roleRepo.ListPermissionIDsByRole(ctx, &contractrepository.RbacRoleListPermissionIDsReq{RoleIDs: []int64{row.ID}})
		if err != nil {
			return nil, err
		}
		row.PermissionIDs = permissionIDs
	}
	return rows, nil
}
