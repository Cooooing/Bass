package usecase

import (
	"context"
	"log/slog"
	"strings"
	"time"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"

	"user/internal/biz/model"

	"github.com/samber/lo"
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

type GetRoleReq struct {
	RoleID int64
	Realm  commonenum.LoginRealm
}

type MapRolesReq struct {
	RoleIDs []int64
	Realm   commonenum.LoginRealm
}

type PageRolesReq struct {
	Page    *commonmodel.PageReq
	Realm   commonenum.LoginRealm
	Name    *string
	Enabled *bool
}

type ExistRoleReq struct {
	Realm   commonenum.LoginRealm
	Name    *string
	UserID  *int64
	Enabled *bool
}

type PageUserRolesReq struct {
	UserID int64
	Page   *commonmodel.PageReq
	Realm  commonenum.LoginRealm
}

type UpsertRoleReq struct {
	ID          int64
	Realm       commonenum.LoginRealm
	Name        string
	Description string
	Enabled     *bool
	OperatorID  int64
}

type DeleteRoleReq struct {
	RoleID int64
	Realm  commonenum.LoginRealm
}

type SetRolePermissionsReq struct {
	RoleID        int64
	Realm         commonenum.LoginRealm
	PermissionIDs []int64
	OperatorID    int64
}

type GrantRoleReq struct {
	UserID     int64
	RoleID     int64
	Realm      commonenum.LoginRealm
	OperatorID int64
}

type RevokeRoleReq struct {
	UserID int64
	RoleID int64
	Realm  commonenum.LoginRealm
}

// SetUserRolesReq 描述账号在一个登录域内的完整角色授权集合。
type SetUserRolesReq struct {
	UserID      int64
	Realm       commonenum.LoginRealm
	Assignments []SetUserRolesAssignment
	OperatorID  int64
}

type SetUserRolesAssignment struct {
	RoleID    int64
	ExpiresAt *time.Time
}

func (u *RbacRoleUsecase) GetRole(ctx context.Context, req *GetRoleReq) (*model.RbacRole, error) {
	if req == nil || req.RoleID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	row, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.RoleID)})
	if err != nil || row == nil {
		return nil, err
	}
	rows, err := u.withPermissionIDs(ctx, req.Realm, []*model.RbacRole{row})
	if err != nil {
		return nil, err
	}
	return rows[0], nil
}

func (u *RbacRoleUsecase) MapRoles(ctx context.Context, req *MapRolesReq) ([]*model.RbacRole, error) {
	if req == nil || len(req.RoleIDs) == 0 {
		return []*model.RbacRole{}, nil
	}
	roleIDs := lo.Uniq(req.RoleIDs)
	rows, err := u.roleRepo.List(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, IDs: roleIDs})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (u *RbacRoleUsecase) PageRoles(ctx context.Context, req *PageRolesReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	if req == nil {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var name *string
	if req.Name != nil {
		value := strings.ToLower(strings.TrimSpace(*req.Name))
		if value != "" {
			name = &value
		}
	}
	rows, result, err := u.roleRepo.Page(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, Name: name, Enabled: req.Enabled}, req.Page)
	if err != nil {
		return nil, nil, err
	}
	rows, err = u.withPermissionIDs(ctx, req.Realm, rows)
	return rows, result, err
}

func (u *RbacRoleUsecase) ExistRole(ctx context.Context, req *ExistRoleReq) (bool, *time.Time, error) {
	if req == nil {
		return false, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var name *string
	if req.Name != nil {
		value := strings.ToLower(strings.TrimSpace(*req.Name))
		name = &value
	}
	exists, err := u.roleRepo.Exist(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, Name: name, UserID: req.UserID, Enabled: req.Enabled})
	if err != nil || !exists || req.UserID == nil || name == nil {
		return exists, nil, err
	}
	expiresAt, err := u.roleRepo.NearestUserRoleExpiry(ctx, &contractrepository.RbacRoleNearestUserRoleExpiryReq{Realm: req.Realm, UserID: *req.UserID, RoleName: name, Enabled: req.Enabled})
	return exists, expiresAt, err
}

func (u *RbacRoleUsecase) PageUserRoles(ctx context.Context, req *PageUserRolesReq) ([]*model.RbacUserRole, *commonmodel.PageResp, error) {
	if req == nil || req.UserID == 0 {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	rows, result, err := u.roleRepo.PageUserRoles(ctx, &contractrepository.RbacRolePageUserRolesReq{UserID: req.UserID, Realm: req.Realm}, req.Page)
	if err != nil {
		return nil, nil, err
	}
	roles := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, row.Role)
	}
	roles, err = u.withPermissionIDs(ctx, req.Realm, roles)
	if err != nil {
		return nil, nil, err
	}
	for index, role := range roles {
		rows[index].Role = role
	}
	return rows, result, nil
}

func (u *RbacRoleUsecase) UpsertRole(ctx context.Context, req *UpsertRoleReq) (*model.RbacRole, error) {
	if req == nil || strings.TrimSpace(req.Name) == "" || req.OperatorID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if req.ID != 0 {
		existing, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.ID)})
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	existing, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, Name: &name})
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.ID != req.ID {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var saved *model.RbacRole
	if req.ID == 0 {
		enabled := req.Enabled == nil || *req.Enabled
		saved, err = u.roleRepo.Create(ctx, &contractrepository.RbacRoleCreateReq{Realm: req.Realm, Name: name, Description: strings.TrimSpace(req.Description), Enabled: enabled, CreatedBy: new(req.OperatorID), UpdatedBy: new(req.OperatorID)})
	} else {
		saved, err = u.roleRepo.Update(ctx, &contractrepository.RbacRoleUpdateReq{ID: req.ID, Realm: req.Realm, Name: name, Description: strings.TrimSpace(req.Description), Enabled: req.Enabled, UpdatedBy: req.OperatorID})
	}
	if err == nil {
		if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
			slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
		}
	}
	return saved, err
}

func (u *RbacRoleUsecase) DeleteRole(ctx context.Context, req *DeleteRoleReq) error {
	if req == nil || req.RoleID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.RoleID)})
	if err != nil {
		return err
	}
	if role == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		return u.roleRepo.DeleteByIDs(txCtx, &contractrepository.RbacRoleDeleteByIDsReq{Realm: req.Realm, IDs: []int64{req.RoleID}})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
	}
	return nil
}

func (u *RbacRoleUsecase) SetRolePermissions(ctx context.Context, req *SetRolePermissionsReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.RoleID)})
	if err != nil {
		return err
	}
	if role == nil || req.OperatorID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	for _, permissionID := range req.PermissionIDs {
		if permissionID <= 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	permissionIDs := lo.Uniq(req.PermissionIDs)
	if len(permissionIDs) > 0 {
		permissions, err := u.permissionRepo.Map(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, IDs: permissionIDs})
		if err != nil {
			return err
		}
		if len(permissions) != len(permissionIDs) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		return u.roleRepo.ReplaceRolePermissions(txCtx, &contractrepository.RbacRoleReplacePermissionsReq{RoleID: req.RoleID, PermissionIDs: req.PermissionIDs, UpdatedBy: req.OperatorID})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
	}
	return nil
}

func (u *RbacRoleUsecase) SetUserRoles(ctx context.Context, req *SetUserRolesReq) error {
	if req == nil || req.UserID == 0 || req.OperatorID == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, err := u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(req.UserID)}); err != nil {
		return err
	}
	roleIDs := make([]int64, 0, len(req.Assignments))
	for _, assignment := range req.Assignments {
		if assignment.RoleID == 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		roleIDs = append(roleIDs, assignment.RoleID)
	}
	uniqueRoleIDs := lo.Uniq(roleIDs)
	if len(uniqueRoleIDs) != len(roleIDs) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if len(uniqueRoleIDs) > 0 {
		roles, err := u.roleRepo.Map(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, IDs: uniqueRoleIDs})
		if err != nil {
			return err
		}
		if len(roles) != len(uniqueRoleIDs) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	assignments := make([]contractrepository.RbacRoleReplaceUserRolesAssignment, 0, len(req.Assignments))
	for _, assignment := range req.Assignments {
		assignments = append(assignments, contractrepository.RbacRoleReplaceUserRolesAssignment{RoleID: assignment.RoleID, GrantedBy: req.OperatorID, ExpiresAt: assignment.ExpiresAt})
	}
	if err := u.tx(ctx, func(txCtx context.Context) error {
		return u.roleRepo.ReplaceUserRoles(txCtx, &contractrepository.RbacRoleReplaceUserRolesReq{UserID: req.UserID, Realm: req.Realm, Assignments: assignments})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAuthorization(ctx, req.Realm, req.UserID); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "user_id", req.UserID, "error", err)
	}
	return nil
}

func (u *RbacRoleUsecase) GrantRole(ctx context.Context, req *GrantRoleReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.RoleID)})
	if err != nil {
		return err
	}
	if role == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if _, err = u.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(req.UserID)}); err != nil {
		return err
	}
	if err = u.roleRepo.GrantRole(ctx, &contractrepository.RbacRoleGrantReq{UserID: req.UserID, RoleID: req.RoleID, GrantedBy: req.OperatorID}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAuthorization(ctx, req.Realm, req.UserID); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "user_id", req.UserID, "error", err)
	}
	return nil
}

func (u *RbacRoleUsecase) RevokeRole(ctx context.Context, req *RevokeRoleReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	role, err := u.roleRepo.Get(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, ID: new(req.RoleID)})
	if err != nil {
		return err
	}
	if role == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.roleRepo.RevokeRole(ctx, &contractrepository.RbacRoleRevokeReq{UserID: req.UserID, RoleID: req.RoleID}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAuthorization(ctx, req.Realm, req.UserID); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "user_id", req.UserID, "error", err)
	}
	return nil
}

func (u *RbacRoleUsecase) withPermissionIDs(ctx context.Context, realm commonenum.LoginRealm, rows []*model.RbacRole) ([]*model.RbacRole, error) {
	roleIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row != nil {
			roleIDs = append(roleIDs, row.ID)
		}
	}
	permissionIDsByRole, err := u.roleRepo.MapPermissionIDsByRole(ctx, &contractrepository.RbacRoleMapPermissionIDsReq{Realm: realm, RoleIDs: roleIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row != nil {
			row.PermissionIDs = permissionIDsByRole[row.ID]
		}
	}
	return rows, nil
}
