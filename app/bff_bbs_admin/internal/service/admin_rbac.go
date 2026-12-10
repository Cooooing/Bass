package service

import (
	"context"

	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

type AdminRbacService struct {
	adminuserv1.UnimplementedAdminRbacAccountServiceServer
	adminuserv1.UnimplementedAdminRbacAPIServiceServer
	adminuserv1.UnimplementedAdminRbacPermissionServiceServer
	adminuserv1.UnimplementedAdminRbacRoleServiceServer
	accountUsecase    *usecase.RbacAccountUsecase
	apiUsecase        *usecase.RbacAPIUsecase
	roleUsecase       *usecase.RbacRoleUsecase
	permissionUsecase *usecase.RbacPermissionUsecase
}

func NewAdminRbacService(accountUsecase *usecase.RbacAccountUsecase, apiUsecase *usecase.RbacAPIUsecase, roleUsecase *usecase.RbacRoleUsecase, permissionUsecase *usecase.RbacPermissionUsecase) *AdminRbacService {
	return &AdminRbacService{accountUsecase: accountUsecase, apiUsecase: apiUsecase, roleUsecase: roleUsecase, permissionUsecase: permissionUsecase}
}

func (s *AdminRbacService) RegisterGrpc(gs *grpc.Server) {}

func (s *AdminRbacService) RegisterHTTP(hs *http.Server) {
	adminuserv1.RegisterAdminRbacAccountServiceHTTPServer(hs, s)
	adminuserv1.RegisterAdminRbacAPIServiceHTTPServer(hs, s)
	adminuserv1.RegisterAdminRbacPermissionServiceHTTPServer(hs, s)
	adminuserv1.RegisterAdminRbacRoleServiceHTTPServer(hs, s)
}

func (s *AdminRbacService) operator(ctx context.Context) (int64, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil || user.ID == 0 {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	return user.ID, nil
}
