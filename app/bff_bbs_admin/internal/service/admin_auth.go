package service

import (
	"context"
	"strings"
	"time"

	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AdminAuthService struct {
	adminuserv1.UnimplementedAdminAuthServiceServer
	authUsecase          *usecase.AdminAuthUsecase
	authorizationUsecase *usecase.RbacAuthorizationUsecase
}

func NewAdminAuthService(authUsecase *usecase.AdminAuthUsecase, authorizationUsecase *usecase.RbacAuthorizationUsecase) *AdminAuthService {
	return &AdminAuthService{authUsecase: authUsecase, authorizationUsecase: authorizationUsecase}
}

func (s *AdminAuthService) RegisterGrpc(gs *grpc.Server) {}

func (s *AdminAuthService) RegisterHTTP(hs *http.Server) {
	adminuserv1.RegisterAdminAuthServiceHTTPServer(hs, s)
}

func (s *AdminAuthService) Login(ctx context.Context, req *adminuserv1.Login_Req) (*adminuserv1.Login_Resp, error) {
	if req == nil || req.GetPasswordCredential() == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
	}
	credential := req.GetPasswordCredential()
	if strings.TrimSpace(credential.GetAccount()) == "" || strings.TrimSpace(credential.GetPassword()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
	}
	result, err := s.authUsecase.Login(ctx, &usecase.AdminLoginReq{Account: strings.TrimSpace(credential.GetAccount()), Password: credential.GetPassword(), Code: strings.TrimSpace(credential.GetCode())})
	if err != nil {
		return nil, err
	}
	return s.tokenPairToProto(result), nil
}

func (s *AdminAuthService) RefreshToken(ctx context.Context, req *adminuserv1.RefreshToken_Req) (*adminuserv1.RefreshToken_Resp, error) {
	if req == nil || strings.TrimSpace(req.GetRefreshToken()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REFRESH_TOKEN_REQUIRED)
	}
	result, err := s.authUsecase.RefreshToken(ctx, &usecase.RefreshTokenReq{RefreshToken: strings.TrimSpace(req.GetRefreshToken())})
	if err != nil {
		return nil, err
	}
	return &adminuserv1.RefreshToken_Resp{AccessToken: result.AccessToken, RefreshToken: result.RefreshToken, AccessTokenExpiresAt: s.timestamp(result.AccessTokenExpiresAt), RefreshTokenExpiresAt: s.timestamp(result.RefreshTokenExpiresAt), SessionExpiresAt: s.timestamp(result.SessionExpiresAt)}, nil
}

func (s *AdminAuthService) Logout(ctx context.Context, req *adminuserv1.Logout_Req) (*adminuserv1.Logout_Resp, error) {
	token, ok := util.GetContextValue[string](ctx, constant.CtxToken)
	if !ok || token == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	return &adminuserv1.Logout_Resp{}, s.authUsecase.Logout(ctx, &usecase.LogoutReq{AccessToken: token})
}

func (s *AdminAuthService) GetPrincipal(ctx context.Context, req *adminuserv1.GetPrincipal_Req) (*adminuserv1.GetPrincipal_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	principal, err := s.authorizationUsecase.GetPrincipal(ctx, &usecase.GetPrincipalReq{UserID: user.ID})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.GetPrincipal_Resp{Roles: make([]*adminuserv1.GetPrincipal_Resp_Role, 0, len(principal.Roles)), Permissions: make([]*adminuserv1.GetPrincipal_Resp_Permission, 0, len(principal.Permissions))}
	for _, role := range principal.Roles {
		resp.Roles = append(resp.Roles, &adminuserv1.GetPrincipal_Resp_Role{Id: role.ID, Name: role.Name})
	}
	for _, permission := range principal.Permissions {
		resp.Permissions = append(resp.Permissions, &adminuserv1.GetPrincipal_Resp_Permission{Id: permission.ID, Type: permission.Type, ParentId: permission.ParentID, Route: permission.Route, Icon: permission.Icon, Sort: permission.Sort})
	}
	return resp, nil
}

func (s *AdminAuthService) GetCurrentAvatar(ctx context.Context, req *adminuserv1.GetCurrentAvatar_Req) (*adminuserv1.GetCurrentAvatar_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil || user.Name == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	avatar, err := s.authUsecase.GetAvatar(ctx, &usecase.GetAvatarReq{AccountName: user.Name})
	if err != nil {
		return nil, err
	}
	return &adminuserv1.GetCurrentAvatar_Resp{RawBody: &commonv1.ImageResp{Data: avatar.Data, ContentType: avatar.ContentType}}, nil
}

func (s *AdminAuthService) tokenPairToProto(row *model.TokenPair) *adminuserv1.Login_Resp {
	return &adminuserv1.Login_Resp{AccessToken: row.AccessToken, RefreshToken: row.RefreshToken, AccessTokenExpiresAt: s.timestamp(row.AccessTokenExpiresAt), RefreshTokenExpiresAt: s.timestamp(row.RefreshTokenExpiresAt), SessionExpiresAt: s.timestamp(row.SessionExpiresAt)}
}

func (s *AdminAuthService) timestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}
