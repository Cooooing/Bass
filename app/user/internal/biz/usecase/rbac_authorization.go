package usecase

import (
	"context"
	"slices"
	"strings"
	"time"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	cerrors "common/proto/gen/common/errors/v1"

	"user/internal/biz/model"
	"user/internal/enum"
)

type RbacAuthorizationUsecase struct {
	accountRepo    contractrepository.AccountRepo
	roleRepo       contractrepository.RbacRoleRepo
	permissionRepo contractrepository.RbacPermissionRepo
	apiRepo        contractrepository.RbacAPIRepo
	authCacheRepo  contractcache.AuthCacheRepo
}

func NewRbacAuthorizationUsecase(accountRepo contractrepository.AccountRepo, roleRepo contractrepository.RbacRoleRepo, permissionRepo contractrepository.RbacPermissionRepo, apiRepo contractrepository.RbacAPIRepo, authCacheRepo contractcache.AuthCacheRepo) *RbacAuthorizationUsecase {
	return &RbacAuthorizationUsecase{accountRepo: accountRepo, roleRepo: roleRepo, permissionRepo: permissionRepo, apiRepo: apiRepo, authCacheRepo: authCacheRepo}
}

func (u *RbacAuthorizationUsecase) CheckRealmAccess(ctx context.Context, userID int64, realm commonenum.LoginRealm) (bool, error) {
	switch realm {
	case commonenum.LoginRealmBBS, commonenum.LoginRealmGameIdle:
		return true, nil
	case commonenum.LoginRealmBBSAdmin:
		return u.CheckLoginEligibility(ctx, userID)
	default:
		return false, nil
	}
}

func (u *RbacAuthorizationUsecase) CheckLoginEligibility(ctx context.Context, userID int64) (bool, error) {
	roles, err := u.roleRepo.List(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, UserID: new(userID)})
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		if role.Enabled {
			return true, nil
		}
	}
	return false, nil
}

// CheckAPIAccessReq 描述管理端接口权限校验所需的登录态与策略参数。
type CheckAPIAccessReq struct {
	UserID        int64
	OperationCode string
	CacheTTL      time.Duration
	RootRoleName  string
}

func (u *RbacAuthorizationUsecase) CheckAPIAccess(ctx context.Context, req *CheckAPIAccessReq) (bool, error) {
	if req == nil {
		return false, nil
	}
	operationCode := strings.TrimSpace(req.OperationCode)
	api, err := u.apiRepo.Get(ctx, &contractrepository.RbacAPIReq{Realm: commonenum.LoginRealmBBSAdmin, OperationCode: &operationCode})
	if err != nil || api == nil || !api.Active {
		return false, err
	}
	if !api.AuthorizationRequired {
		return true, nil
	}
	if req.UserID == 0 {
		return false, nil
	}
	authorization, err := u.Authorization(ctx, req.UserID, req.CacheTTL, req.RootRoleName)
	if err != nil {
		return false, err
	}
	return authorization.IsRoot || slices.Contains(authorization.APICodes, api.OperationCode), nil
}

func (u *RbacAuthorizationUsecase) Authorization(ctx context.Context, userID int64, cacheTTL time.Duration, rootRoleName string) (*model.RbacAuthorization, error) {
	cacheTTL = u.clampPermissionCacheTTL(cacheTTL)
	if cacheTTL > 0 {
		if cached, ok, err := u.authCacheRepo.GetAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, userID); err == nil && ok {
			return cached, nil
		}
	}
	if err := u.requireNormalAccount(ctx, userID); err != nil {
		return nil, err
	}
	roles, isRoot, err := u.enabledRoles(ctx, userID, rootRoleName)
	if err != nil {
		return nil, err
	}
	permissions, err := u.permissionsForRoles(ctx, roles, isRoot)
	if err != nil {
		return nil, err
	}
	apiCodes, err := u.apiCodesForPermissions(ctx, permissions, isRoot)
	if err != nil {
		return nil, err
	}
	result := &model.RbacAuthorization{IsRoot: isRoot, Roles: roles, Permissions: permissions, APICodes: apiCodes}
	if cacheTTL > 0 {
		_ = u.authCacheRepo.SaveAdminAuthorization(ctx, commonenum.LoginRealmBBSAdmin, userID, result, cacheTTL)
	}
	return result, nil
}

func (u *RbacAuthorizationUsecase) requireNormalAccount(ctx context.Context, userID int64) error {
	account, err := u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(userID)})
	if err != nil {
		return err
	}
	if account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	return nil
}

func (u *RbacAuthorizationUsecase) enabledRoles(ctx context.Context, userID int64, rootRoleName string) ([]*model.RbacRole, bool, error) {
	roles, err := u.roleRepo.List(ctx, &contractrepository.RbacRoleReq{Realm: commonenum.LoginRealmBBSAdmin, UserID: new(userID)})
	if err != nil {
		return nil, false, err
	}
	result := make([]*model.RbacRole, 0, len(roles))
	isRoot := false
	for _, role := range roles {
		if role.Enabled {
			result = append(result, role)
			isRoot = isRoot || role.Name == strings.TrimSpace(rootRoleName)
		}
	}
	if len(result) == 0 {
		return nil, false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	return result, isRoot, nil
}

func (u *RbacAuthorizationUsecase) permissionsForRoles(ctx context.Context, roles []*model.RbacRole, isRoot bool) ([]*model.RbacPermission, error) {
	allPermissions, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: commonenum.LoginRealmBBSAdmin})
	if err != nil {
		return nil, err
	}
	allowedPermissionIDs, err := u.allowedPermissionIDs(ctx, roles, allPermissions, isRoot)
	if err != nil {
		return nil, err
	}
	return u.permissionTree(allPermissions, allowedPermissionIDs), nil
}

func (u *RbacAuthorizationUsecase) allowedPermissionIDs(ctx context.Context, roles []*model.RbacRole, allPermissions []*model.RbacPermission, isRoot bool) (map[int64]struct{}, error) {
	allowedPermissionIDs := make(map[int64]struct{}, len(allPermissions))
	if isRoot {
		for _, permission := range allPermissions {
			if permission.Enabled {
				allowedPermissionIDs[permission.ID] = struct{}{}
			}
		}
		return allowedPermissionIDs, nil
	}
	roleIDs := make([]int64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	permissionIDs, err := u.roleRepo.ListPermissionIDsByRole(ctx, &contractrepository.RbacRoleListPermissionIDsReq{RoleIDs: roleIDs})
	if err != nil {
		return nil, err
	}
	for _, permissionID := range permissionIDs {
		allowedPermissionIDs[permissionID] = struct{}{}
	}
	return allowedPermissionIDs, nil
}

func (u *RbacAuthorizationUsecase) permissionTree(allPermissions []*model.RbacPermission, allowedPermissionIDs map[int64]struct{}) []*model.RbacPermission {
	permissionByID := make(map[int64]*model.RbacPermission, len(allPermissions))
	for _, permission := range allPermissions {
		permissionByID[permission.ID] = permission
	}
	for permissionID := range allowedPermissionIDs {
		permission := permissionByID[permissionID]
		if permission == nil {
			continue
		}
		for parentID := permission.ParentID; parentID != nil; {
			parent := permissionByID[*parentID]
			if parent == nil {
				break
			}
			allowedPermissionIDs[parent.ID] = struct{}{}
			parentID = parent.ParentID
		}
	}
	permissions := make([]*model.RbacPermission, 0, len(allowedPermissionIDs))
	for _, permission := range allPermissions {
		if _, ok := allowedPermissionIDs[permission.ID]; !ok || !permission.Enabled {
			continue
		}
		if !u.hasEnabledPermissionAncestors(permission, permissionByID) {
			continue
		}
		permissions = append(permissions, permission)
	}
	return permissions
}

func (u *RbacAuthorizationUsecase) apiCodesForPermissions(ctx context.Context, permissions []*model.RbacPermission, isRoot bool) ([]string, error) {
	if isRoot {
		return nil, nil
	}
	permissionIDs := make([]int64, 0, len(permissions))
	for _, permission := range permissions {
		permissionIDs = append(permissionIDs, permission.ID)
	}
	apiIDs, err := u.permissionRepo.ListAPIIDsByPermissions(ctx, &contractrepository.RbacPermissionListAPIIDsReq{PermissionIDs: permissionIDs})
	if err != nil {
		return nil, err
	}
	apis, err := u.apiRepo.List(ctx, &contractrepository.RbacAPIReq{Realm: commonenum.LoginRealmBBSAdmin, IDs: apiIDs})
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(apis))
	for _, api := range apis {
		if api.Active && api.AuthorizationRequired {
			result = append(result, api.OperationCode)
		}
	}
	return result, nil
}

func (u *RbacAuthorizationUsecase) hasEnabledPermissionAncestors(permission *model.RbacPermission, permissionByID map[int64]*model.RbacPermission) bool {
	visited := map[int64]struct{}{permission.ID: {}}
	for parentID := permission.ParentID; parentID != nil; {
		if _, seen := visited[*parentID]; seen {
			return false
		}
		visited[*parentID] = struct{}{}
		parent := permissionByID[*parentID]
		if parent == nil || !parent.Enabled {
			return false
		}
		parentID = parent.ParentID
	}
	return true
}

func (u *RbacAuthorizationUsecase) clampPermissionCacheTTL(value time.Duration) time.Duration {
	if value <= 0 {
		return 0
	}
	maximum := 24 * time.Hour
	if value > maximum {
		return maximum
	}
	return value
}
