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
		if err := u.roleRepo.GrantRole(txCtx, root.ID, role.ID, root.ID, nil); err != nil {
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
	role, err := u.roleRepo.GetRoleByName(ctx, commonenum.LoginRealmBBSAdmin, strings.TrimSpace(req.RoleName))
	if err != nil {
		return nil, err
	}
	if role == nil {
		return u.roleRepo.SaveRole(ctx, &model.RbacRole{Realm: commonenum.LoginRealmBBSAdmin, Name: strings.TrimSpace(req.RoleName), Enabled: true})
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

func (u *RbacRoleUsecase) GetRole(ctx context.Context, roleID int64) (*model.RbacRole, error) {
	if roleID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	row, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, roleID)
	if err != nil || row == nil {
		return nil, err
	}
	rows, err := u.withPermissionIDs(ctx, []*model.RbacRole{row})
	if err != nil {
		return nil, err
	}
	return rows[0], nil
}

func (u *RbacRoleUsecase) PageRoles(ctx context.Context, page *commonmodel.PageReq, keyword string) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	rows, result, err := u.roleRepo.PageRoles(ctx, commonenum.LoginRealmBBSAdmin, page, keyword)
	if err != nil {
		return nil, nil, err
	}
	rows, err = u.withPermissionIDs(ctx, rows)
	return rows, result, err
}

func (u *RbacRoleUsecase) PageUserRoles(ctx context.Context, userID int64, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	if userID == 0 {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	rows, result, err := u.roleRepo.PageRolesByUser(ctx, commonenum.LoginRealmBBSAdmin, userID, page)
	if err != nil {
		return nil, nil, err
	}
	rows, err = u.withPermissionIDs(ctx, rows)
	return rows, result, err
}

func (u *RbacRoleUsecase) UpsertRole(ctx context.Context, row *model.RbacRole, operatorID int64, rootRoleName string) (*model.RbacRole, error) {
	if row == nil || strings.TrimSpace(row.Name) == "" || operatorID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if row.ID != 0 {
		existing, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, row.ID)
		if err != nil || existing == nil || existing.Name == strings.TrimSpace(rootRoleName) || existing.Name != row.Name {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	row.Realm = commonenum.LoginRealmBBSAdmin
	row.UpdatedBy = new(operatorID)
	if row.ID == 0 {
		row.CreatedBy = new(operatorID)
	}
	saved, err := u.roleRepo.SaveRole(ctx, row)
	if err == nil {
		_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	}
	return saved, err
}

func (u *RbacRoleUsecase) DeleteRole(ctx context.Context, roleID int64, rootRoleName string) error {
	role, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, roleID)
	if err != nil || role == nil || role.Name == strings.TrimSpace(rootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		return u.roleRepo.DeleteRole(txCtx, commonenum.LoginRealmBBSAdmin, roleID)
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

func (u *RbacRoleUsecase) SetRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64, operatorID int64, rootRoleName string) error {
	role, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, roleID)
	if err != nil || role == nil || role.Name == strings.TrimSpace(rootRoleName) || operatorID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.validatePermissionIDs(ctx, permissionIDs); err != nil {
		return err
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		if err := u.roleRepo.ReplaceRolePermissions(txCtx, roleID, permissionIDs); err != nil {
			return err
		}
		role.UpdatedBy = new(operatorID)
		_, err := u.roleRepo.SaveRole(txCtx, role)
		return err
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

func (u *RbacRoleUsecase) GrantRole(ctx context.Context, userID int64, roleID int64, operatorID int64, rootRoleName string) error {
	role, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, roleID)
	if err != nil || role == nil || role.Name == strings.TrimSpace(rootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, err = u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(userID)}); err != nil {
		return err
	}
	if err = u.roleRepo.GrantRole(ctx, userID, roleID, operatorID, nil); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, userID)
	return nil
}

func (u *RbacRoleUsecase) RevokeRole(ctx context.Context, userID int64, roleID int64, rootRoleName string) error {
	role, err := u.roleRepo.GetRole(ctx, commonenum.LoginRealmBBSAdmin, roleID)
	if err != nil || role == nil || role.Name == strings.TrimSpace(rootRoleName) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.roleRepo.RevokeRole(ctx, userID, roleID); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, userID)
	return nil
}

func (u *RbacRoleUsecase) validatePermissionIDs(ctx context.Context, permissionIDs []int64) error {
	for _, permissionID := range permissionIDs {
		if permissionID == 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		permission, err := u.permissionRepo.GetPermission(ctx, commonenum.LoginRealmBBSAdmin, permissionID)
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
		permissionIDs, err := u.roleRepo.ListPermissionIDsByRole(ctx, []int64{row.ID})
		if err != nil {
			return nil, err
		}
		row.PermissionIDs = permissionIDs
	}
	return rows, nil
}
