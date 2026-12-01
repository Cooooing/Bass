package server

import (
	"context"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	servermiddleware "common/pkg/server/middleware"
	"common/pkg/util"
	adminv1 "common/proto/gen/bff_bbs_admin/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/config"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
)

func NewHTTPAuthorizationMiddlewares(c *config.Bootstrap, userClient *rpc.UserClient) []middleware.Middleware {
	publicOperations := map[string]struct{}{
		adminv1.OperationAdminAuthServiceLogin:            {},
		adminv1.OperationAdminAuthServiceRefreshToken:     {},
		commonv1.OperationCommonSystemServiceHealthSystem: {},
	}
	rootOperations := map[string]struct{}{
		adminv1.OperationAdminRbacServicePageAccounts:       {},
		adminv1.OperationAdminRbacServicePageAccountRoles:   {},
		adminv1.OperationAdminRbacServicePageAPIs:           {},
		adminv1.OperationAdminRbacServicePageRoles:          {},
		adminv1.OperationAdminRbacServiceUpsertRole:         {},
		adminv1.OperationAdminRbacServiceDeleteRole:         {},
		adminv1.OperationAdminRbacServiceSetRolePermissions: {},
		adminv1.OperationAdminRbacServicePagePermissions:    {},
		adminv1.OperationAdminRbacServiceUpsertPermission:   {},
		adminv1.OperationAdminRbacServiceDeletePermission:   {},
		adminv1.OperationAdminRbacServiceGrantRole:          {},
		adminv1.OperationAdminRbacServiceRevokeRole:         {},
	}
	requiresAuthentication := func(_ context.Context, operation string) bool {
		_, isPublic := publicOperations[operation]
		return !isPublic
	}
	requiresCatalogCheck := func(_ context.Context, operation string) bool {
		return operation != commonv1.OperationCommonSystemServiceHealthSystem
	}
	return []middleware.Middleware{
		selector.Server(servermiddleware.UserAuthMiddleware(userClient.Auth, commonenum.LoginRealmBBSAdmin)).Match(requiresAuthentication).Build(),
		selector.Server(adminAuthorizationMiddleware(c, userClient, rootOperations)).Match(requiresCatalogCheck).Build(),
	}
}

func adminAuthorizationMiddleware(c *config.Bootstrap, userClient *rpc.UserClient, rootOperations map[string]struct{}) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			requestTransport, ok := transport.FromServerContext(ctx)
			if !ok || requestTransport.Operation() == "" {
				return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
			}
			user, _ := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
			userID := int64(0)
			if user != nil {
				userID = user.ID
			}
			resp, err := userClient.RbacAuthorization.CheckAPIAccess(ctx, &userv1.CheckAPIAccess_Req{UserId: userID, OperationCode: requestTransport.Operation(), CacheTtl: c.GetBusiness().GetAuthorization().GetPermissionCacheTtl(), RootRoleName: c.GetBusiness().GetAuthorization().GetRootRole().GetName()})
			if err != nil {
				return nil, err
			}
			if !resp.GetAllowed() {
				return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
			}
			if _, requiresRoot := rootOperations[requestTransport.Operation()]; requiresRoot {
				if userID == 0 {
					return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
				}
				principal, err := userClient.RbacAuthorization.GetPrincipal(ctx, &userv1.GetPrincipal_Req{UserId: userID, CacheTtl: c.GetBusiness().GetAuthorization().GetPermissionCacheTtl(), RootRoleName: c.GetBusiness().GetAuthorization().GetRootRole().GetName()})
				if err != nil {
					return nil, err
				}
				if !hasRootRole(principal.GetRoles(), c.GetBusiness().GetAuthorization().GetRootRole().GetName()) {
					return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
				}
			}
			return handler(ctx, req)
		}
	}
}

func hasRootRole(roles []*userv1.RbacRole, rootRoleName string) bool {
	for _, role := range roles {
		if role.GetName() == rootRoleName {
			return true
		}
	}
	return false
}
