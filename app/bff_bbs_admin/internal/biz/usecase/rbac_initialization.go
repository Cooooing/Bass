package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"
	"bff_bbs_admin/internal/biz/model"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/config"
)

// AdminRbacInitializationUsecase 在应用启动阶段初始化管理端 RBAC 基础设施。
type AdminRbacInitializationUsecase struct {
	config        *config.Bootstrap
	accountRepo   contractrpc.RbacAccountRepo
	roleRepo      contractrpc.RbacRoleRepo
	apiRepo       contractrpc.RbacAPIRepo
	authorization *AuthorizationUsecase
}

func NewAdminRbacInitializationUsecase(config *config.Bootstrap, accountRepo contractrpc.RbacAccountRepo, roleRepo contractrpc.RbacRoleRepo, apiRepo contractrpc.RbacAPIRepo, authorization *AuthorizationUsecase) *AdminRbacInitializationUsecase {
	return &AdminRbacInitializationUsecase{config: config, accountRepo: accountRepo, roleRepo: roleRepo, apiRepo: apiRepo, authorization: authorization}
}

func (u *AdminRbacInitializationUsecase) Start(ctx context.Context) error {
	if u.config == nil || u.config.GetBusiness() == nil {
		return fmt.Errorf("admin business authorization configuration is required")
	}
	authorization := u.config.GetBusiness().GetAuthorization()
	if authorization == nil || authorization.GetRootAccount() == nil || authorization.GetRootRole() == nil {
		return fmt.Errorf("admin business authorization configuration is required")
	}
	rootAccount := authorization.GetRootAccount()
	rootRole := authorization.GetRootRole()
	if strings.TrimSpace(rootAccount.GetPassword()) == "" {
		return fmt.Errorf("admin root account password is required")
	}
	startupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	userID, err := u.accountRepo.EnsureAccount(startupCtx, &contractrpc.EnsureAccountReq{Name: rootAccount.GetUsername(), Password: rootAccount.GetPassword()})
	if err != nil {
		return fmt.Errorf("ensure configured admin account: %w", err)
	}
	rootRoleName := strings.ToLower(strings.TrimSpace(rootRole.GetName()))
	if rootRoleName == "" {
		return fmt.Errorf("admin root role name is required")
	}
	role, err := u.configuredRole(startupCtx, rootRoleName)
	if err != nil {
		return fmt.Errorf("load configured admin role: %w", err)
	}
	if role == nil {
		var roleID int64
		role, err = u.roleRepo.UpsertRole(startupCtx, &contractrpc.UpsertRoleReq{ID: roleID, Realm: commonenum.LoginRealmBBSAdmin.String(), Name: rootRoleName, Enabled: new(true), OperatorID: userID})
		if err != nil {
			return fmt.Errorf("ensure configured admin role: %w", err)
		}
	}
	if !role.Enabled {
		return fmt.Errorf("configured admin role %q is disabled", rootRoleName)
	}
	if err := u.roleRepo.GrantRole(startupCtx, &contractrpc.GrantRoleReq{UserID: userID, Realm: commonenum.LoginRealmBBSAdmin.String(), RoleID: role.ID, OperatorID: userID}); err != nil {
		return fmt.Errorf("assign configured admin role: %w", err)
	}
	u.authorization.InvalidateRootRole(startupCtx, rootRoleName, userID)
	apiOperations := u.authorization.apiOperations()
	if !slices.ContainsFunc(apiOperations, func(row contractrpc.SyncAPIOperation) bool {
		return row.OperationCode == commonv1.OperationCommonSystemServiceHealthSystem
	}) {
		return fmt.Errorf("admin api catalog is missing the public health operation")
	}
	if err := u.apiRepo.SyncAPIs(startupCtx, &contractrpc.SyncAPIsReq{Realm: commonenum.LoginRealmBBSAdmin.String(), Rows: apiOperations}); err != nil {
		return fmt.Errorf("sync admin api catalog: %w", err)
	}
	if err := u.authorization.InvalidateOperationCatalog(startupCtx); err != nil {
		return fmt.Errorf("invalidate admin api catalog cache: %w", err)
	}
	return nil
}

func (u *AdminRbacInitializationUsecase) configuredRole(ctx context.Context, name string) (*model.RbacRole, error) {
	roles, err := u.roleRepo.PageRoles(ctx, &commonmodel.PageReq{Page: 1, Size: 1}, &contractrpc.PageRolesReq{Realm: commonenum.LoginRealmBBSAdmin.String(), Name: &name})
	if err != nil {
		return nil, err
	}
	if len(roles.Rows) == 0 {
		return nil, nil
	}
	return roles.Rows[0], nil
}

func (u *AdminRbacInitializationUsecase) Stop(_ context.Context) error {
	return nil
}
