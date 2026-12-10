package usecase

import (
	"context"
	"log/slog"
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
	default:
		return u.CheckLoginEligibility(ctx, userID, realm)
	}
}

func (u *RbacAuthorizationUsecase) CheckLoginEligibility(ctx context.Context, userID int64, realm commonenum.LoginRealm) (bool, error) {
	if userID == 0 {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, ok := commonenum.LoginRealmMap.ToProto(realm); !ok {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	roles, err := u.roleRepo.List(ctx, &contractrepository.RbacRoleReq{Realm: realm, UserID: new(userID)})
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

type AuthorizationReq struct {
	Realm    commonenum.LoginRealm
	UserID   int64
	CacheTTL time.Duration
	IsRoot   bool
}

func (u *RbacAuthorizationUsecase) Authorization(ctx context.Context, req *AuthorizationReq) (*model.RbacAuthorization, error) {
	if req == nil || req.UserID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, ok := commonenum.LoginRealmMap.ToProto(req.Realm); !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if req.IsRoot {
		return u.rootAuthorization(ctx, req.UserID, req.Realm)
	}
	cacheTTL := min(max(req.CacheTTL, 0), 24*time.Hour)
	if cacheTTL > 0 {
		if cached, ok, err := u.authCacheRepo.GetAuthorization(ctx, req.Realm, req.UserID); err == nil && ok {
			return cached, nil
		}
	}
	if err := u.requireNormalAccount(ctx, req.UserID); err != nil {
		return nil, err
	}
	var nearestRoleExpiry *time.Time
	if cacheTTL > 0 {
		var err error
		enabled := true
		nearestRoleExpiry, err = u.roleRepo.NearestUserRoleExpiry(ctx, &contractrepository.RbacRoleNearestUserRoleExpiryReq{Realm: req.Realm, UserID: req.UserID, Enabled: &enabled})
		if err != nil {
			return nil, err
		}
	}
	roles, err := u.enabledRoles(ctx, req.UserID, req.Realm)
	if err != nil {
		return nil, err
	}
	permissionIDs, err := u.permissionIDsForRoles(ctx, roles, req.Realm)
	if err != nil {
		return nil, err
	}
	permissions, effectivePermissionIDs, err := u.permissionsForIDs(ctx, permissionIDs, req.Realm)
	if err != nil {
		return nil, err
	}
	apiCodes, err := u.apiCodesForPermissionIDs(ctx, effectivePermissionIDs, req.Realm)
	if err != nil {
		return nil, err
	}
	result := &model.RbacAuthorization{Roles: roles, Permissions: permissions, APICodes: apiCodes}
	if cacheTTL > 0 {
		if nearestRoleExpiry != nil {
			if remaining := time.Until(*nearestRoleExpiry); remaining < cacheTTL {
				cacheTTL = remaining
			}
		}
		if err := u.authCacheRepo.SaveAuthorization(ctx, req.Realm, req.UserID, result, cacheTTL); err != nil {
			slog.Default().WarnContext(ctx, "authorization cache write failed", "realm", req.Realm.String(), "user_id", req.UserID, "error", err)
		}
	}
	return result, nil
}

func (u *RbacAuthorizationUsecase) rootAuthorization(ctx context.Context, userID int64, realm commonenum.LoginRealm) (*model.RbacAuthorization, error) {
	if err := u.requireNormalAccount(ctx, userID); err != nil {
		return nil, err
	}
	roles, err := u.enabledRoles(ctx, userID, realm)
	if err != nil {
		return nil, err
	}
	allPermissions, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: realm})
	if err != nil {
		return nil, err
	}
	permissionIDs := make(map[int64]struct{}, len(allPermissions))
	for _, permission := range allPermissions {
		permissionIDs[permission.ID] = struct{}{}
	}
	permissions := u.permissionTree(allPermissions, permissionIDs)
	return &model.RbacAuthorization{Roles: roles, Permissions: permissions}, nil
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

func (u *RbacAuthorizationUsecase) enabledRoles(ctx context.Context, userID int64, realm commonenum.LoginRealm) ([]*model.RbacRole, error) {
	roles, err := u.roleRepo.List(ctx, &contractrepository.RbacRoleReq{Realm: realm, UserID: new(userID)})
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacRole, 0, len(roles))
	for _, role := range roles {
		if role.Enabled {
			result = append(result, role)
		}
	}
	return result, nil
}

func (u *RbacAuthorizationUsecase) permissionIDsForRoles(ctx context.Context, roles []*model.RbacRole, realm commonenum.LoginRealm) ([]int64, error) {
	roleIDs := make([]int64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	return u.roleRepo.ListPermissionIDsByRole(ctx, &contractrepository.RbacRoleListPermissionIDsReq{Realm: realm, RoleIDs: roleIDs})
}

func (u *RbacAuthorizationUsecase) permissionsForIDs(ctx context.Context, permissionIDs []int64, realm commonenum.LoginRealm) ([]*model.RbacPermission, []int64, error) {
	allPermissions, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: realm})
	if err != nil {
		return nil, nil, err
	}
	allowedPermissionIDs := make(map[int64]struct{}, len(permissionIDs))
	effectivePermissionIDs := make([]int64, 0, len(permissionIDs))
	permissionByID := make(map[int64]*model.RbacPermission, len(allPermissions))
	for _, permission := range allPermissions {
		permissionByID[permission.ID] = permission
	}
	for _, permissionID := range permissionIDs {
		permission := permissionByID[permissionID]
		if permission == nil || !permission.Enabled || !u.hasEnabledPermissionAncestors(permission, permissionByID) {
			continue
		}
		allowedPermissionIDs[permissionID] = struct{}{}
		effectivePermissionIDs = append(effectivePermissionIDs, permissionID)
	}
	return u.permissionTree(allPermissions, allowedPermissionIDs), effectivePermissionIDs, nil
}

func (u *RbacAuthorizationUsecase) permissionTree(allPermissions []*model.RbacPermission, allowedPermissionIDs map[int64]struct{}) []*model.RbacPermission {
	permissionByID := make(map[int64]*model.RbacPermission, len(allPermissions))
	for _, permission := range allPermissions {
		permissionByID[permission.ID] = permission
	}
	treePermissionIDs := make(map[int64]struct{}, len(allowedPermissionIDs))
	for permissionID := range allowedPermissionIDs {
		treePermissionIDs[permissionID] = struct{}{}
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
			treePermissionIDs[parent.ID] = struct{}{}
			parentID = parent.ParentID
		}
	}
	permissions := make([]*model.RbacPermission, 0, len(treePermissionIDs))
	for _, permission := range allPermissions {
		if _, ok := treePermissionIDs[permission.ID]; !ok || !permission.Enabled {
			continue
		}
		if !u.hasEnabledPermissionAncestors(permission, permissionByID) {
			continue
		}
		permissions = append(permissions, permission)
	}
	return permissions
}

func (u *RbacAuthorizationUsecase) apiCodesForPermissionIDs(ctx context.Context, permissionIDs []int64, realm commonenum.LoginRealm) ([]string, error) {
	if len(permissionIDs) == 0 {
		return []string{}, nil
	}
	apiIDs, err := u.permissionRepo.ListAPIIDsByPermissions(ctx, &contractrepository.RbacPermissionListAPIIDsReq{PermissionIDs: permissionIDs})
	if err != nil {
		return nil, err
	}
	if len(apiIDs) == 0 {
		return []string{}, nil
	}
	apis, err := u.apiRepo.List(ctx, &contractrepository.RbacAPIReq{Realm: realm, IDs: apiIDs})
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
