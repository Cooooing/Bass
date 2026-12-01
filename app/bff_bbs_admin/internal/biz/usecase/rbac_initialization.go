package usecase

import (
	"context"
	"fmt"
	"time"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	adminv1 "common/proto/gen/bff_bbs_admin/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"
)

// AdminRbacInitializationUsecase 在应用启动阶段初始化管理端 RBAC 基础设施。
type AdminRbacInitializationUsecase struct {
	config   *config.Bootstrap
	roleRepo contractrpc.RbacRoleRepo
	apiRepo  contractrpc.RbacAPIRepo
}

func NewAdminRbacInitializationUsecase(config *config.Bootstrap, roleRepo contractrpc.RbacRoleRepo, apiRepo contractrpc.RbacAPIRepo) *AdminRbacInitializationUsecase {
	return &AdminRbacInitializationUsecase{config: config, roleRepo: roleRepo, apiRepo: apiRepo}
}

func (u *AdminRbacInitializationUsecase) Start(ctx context.Context) error {
	authorization := u.config.GetBusiness().GetAuthorization()
	if authorization == nil || authorization.GetRootAccount() == nil || authorization.GetRootRole() == nil {
		return fmt.Errorf("admin business authorization configuration is required")
	}
	rootAccount := authorization.GetRootAccount()
	rootRole := authorization.GetRootRole()
	startupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := u.roleRepo.EnsureRoot(startupCtx, &contractrpc.EnsureRootReq{Username: rootAccount.GetUsername(), Password: rootAccount.GetPassword(), RoleName: rootRole.GetName()}); err != nil {
		return fmt.Errorf("ensure admin root: %w", err)
	}
	if err := u.apiRepo.SyncAPIs(startupCtx, &contractrpc.SyncAPIsReq{Rows: u.apiCatalog()}); err != nil {
		return fmt.Errorf("sync admin api catalog: %w", err)
	}
	return nil
}

func (u *AdminRbacInitializationUsecase) Stop(_ context.Context) error {
	return nil
}

func (u *AdminRbacInitializationUsecase) apiCatalog() []*model.RbacAPI {
	return []*model.RbacAPI{
		{OperationCode: adminv1.OperationAdminAuthServiceLogin, Name: "管理端登录", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationAdminAuthServiceRefreshToken, Name: "续期管理端登录", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationAdminAuthServiceLogout, Name: "退出管理端", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationAdminAuthServiceGetPrincipal, Name: "查看当前管理账号权限", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationAdminAuthServiceGetCurrentAvatar, Name: "查看当前管理账号头像", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationSystemConfigurationServiceGetBusinessConfiguration, Name: "查看管理端业务配置", AuthorizationRequired: false, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServicePageAccounts, Name: "查看后台账号目录", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServicePageAccountRoles, Name: "查看账号后台角色", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServicePageAPIs, Name: "查看管理接口目录", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServicePageRoles, Name: "查看后台角色", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceUpsertRole, Name: "创建或修改后台角色", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceDeleteRole, Name: "删除后台角色", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceSetRolePermissions, Name: "配置角色可用功能", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServicePagePermissions, Name: "查看后台功能菜单", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceUpsertPermission, Name: "创建或修改后台功能", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceDeletePermission, Name: "删除后台功能", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceGrantRole, Name: "为账号分配后台角色", AuthorizationRequired: true, Active: true},
		{OperationCode: adminv1.OperationAdminRbacServiceRevokeRole, Name: "移除账号的后台角色", AuthorizationRequired: true, Active: true},
	}
}
