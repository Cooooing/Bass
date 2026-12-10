package server

import (
	"context"
	"strings"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	servermiddleware "common/pkg/server/middleware"
	"common/pkg/util"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/usecase"

	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	commonv1 "common/proto/gen/common/v1"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
)

func NewHTTPAuthorizationMiddlewares(userClient *rpc.UserClient, authorizationUsecase *usecase.AuthorizationUsecase) []middleware.Middleware {
	userAuth := servermiddleware.UserAuthMiddleware(userClient.Auth, commonenum.LoginRealmBBSAdmin)
	adminAuthorization := &adminAuthorizationMiddleware{userAuth: userAuth, usecase: authorizationUsecase}
	return []middleware.Middleware{selector.Server(adminAuthorization.Middleware()).Match(isAdminOperation).Build()}
}

func isAdminOperation(_ context.Context, operation string) bool {
	return strings.HasPrefix(operation, "/common.api.app.bff_bbs_admin.") || operation == commonv1.OperationCommonSystemServiceHealthSystem
}

type adminAuthorizationMiddleware struct {
	userAuth middleware.Middleware
	usecase  *usecase.AuthorizationUsecase
}

func (m *adminAuthorizationMiddleware) Middleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) { return m.handle(ctx, req, handler) }
	}
}

func (m *adminAuthorizationMiddleware) handle(ctx context.Context, req any, handler middleware.Handler) (any, error) {
	if response, ok := kratoshttp.ResponseWriterFromServerContext(ctx); ok {
		response.Header().Set("Cache-Control", "no-store")
	}
	requestTransport, ok := transport.FromServerContext(ctx)
	if !ok || requestTransport.Operation() == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if requestTransport.Operation() == commonv1.OperationCommonSystemServiceHealthSystem {
		return handler(ctx, req)
	}
	operation, err := m.usecase.GetOperation(ctx, requestTransport.Operation())
	if err != nil {
		return nil, err
	}
	if operation == nil || !operation.Exists || !operation.Active {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	authorizedHandler := m.accessHandler(handler, operation.OperationCode, operation.AuthorizationRequired)
	if m.isAnonymousOperation(operation) {
		return authorizedHandler(ctx, req)
	}
	return m.userAuth(authorizedHandler)(ctx, req)
}

func (m *adminAuthorizationMiddleware) accessHandler(handler middleware.Handler, operationCode string, authorizationRequired bool) middleware.Handler {
	return func(ctx context.Context, req any) (any, error) {
		user, _ := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
		userID := int64(0)
		if user != nil {
			userID = user.ID
		}
		allowed, err := m.usecase.CheckAPIAccess(ctx, &usecase.CheckAPIAccessReq{OperationCode: operationCode, AuthorizationRequired: authorizationRequired, UserID: userID})
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
		}
		return handler(ctx, req)
	}
}

func (m *adminAuthorizationMiddleware) isAnonymousOperation(operation *usecase.AdminOperation) bool {
	return operation.OperationCode == adminuserv1.OperationAdminAuthServiceLogin || operation.OperationCode == adminuserv1.OperationAdminAuthServiceRefreshToken
}
