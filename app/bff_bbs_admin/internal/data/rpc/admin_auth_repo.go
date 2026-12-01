package rpc

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	"common/pkg/server"
	userenum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"

	"github.com/mileusna/useragent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ contractrpc.AdminAuthRepo = (*AdminAuthRepo)(nil)

type AdminAuthRepo struct {
	userClient *rpc.UserClient
}

func NewAdminAuthRepo(userClient *rpc.UserClient) contractrpc.AdminAuthRepo {
	return &AdminAuthRepo{userClient: userClient}
}

func (r *AdminAuthRepo) Login(ctx context.Context, req *contractrpc.LoginReq) (*model.TokenPair, error) {
	uaRaw := server.GetHeader(ctx, constant.HeaderUserAgent)
	ua := useragent.Parse(uaRaw)
	deviceType := userenum.DeviceType_DEVICE_TYPE_DESKTOP
	switch {
	case ua.Bot:
		deviceType = userenum.DeviceType_DEVICE_TYPE_BOT
	case ua.Tablet:
		deviceType = userenum.DeviceType_DEVICE_TYPE_TABLET
	case ua.Mobile:
		deviceType = userenum.DeviceType_DEVICE_TYPE_MOBILE
	}
	resp, err := r.userClient.Auth.Login(ctx, &userv1.Login_Req{
		Type:       userenum.LoginType_LOGIN_TYPE_PASSWORD,
		Realm:      commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBSAdmin),
		Client:     &userv1.Login_Req_ClientInfo{Ip: server.ClientIP(ctx), UserAgent: uaRaw, ClientType: userenum.ClientType_CLIENT_TYPE_WEB, DeviceType: deviceType, OsName: ua.OS, OsVersion: ua.OSVersion, BrowserName: ua.Name, BrowserVersion: ua.Version, AppName: server.GetHeader(ctx, constant.HeaderBassAppName), AppVersion: server.GetHeader(ctx, constant.HeaderBassAppVersion)},
		Credential: &userv1.Login_Req_PasswordCredential_{PasswordCredential: &userv1.Login_Req_PasswordCredential{Account: req.Account, Password: req.Password, Code: req.Code}},
	})
	if err != nil {
		return nil, err
	}
	return r.tokenPair(resp.GetAccessToken(), resp.GetRefreshToken(), resp.GetAccessTokenExpiresAt(), resp.GetRefreshTokenExpiresAt(), resp.GetSessionExpiresAt()), nil
}

func (r *AdminAuthRepo) RefreshToken(ctx context.Context, req *contractrpc.RefreshTokenReq) (*model.TokenPair, error) {
	resp, err := r.userClient.Auth.RefreshToken(ctx, &userv1.RefreshToken_Req{RefreshToken: req.RefreshToken, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBSAdmin)})
	if err != nil {
		return nil, err
	}
	return r.tokenPair(resp.GetAccessToken(), resp.GetRefreshToken(), resp.GetAccessTokenExpiresAt(), resp.GetRefreshTokenExpiresAt(), resp.GetSessionExpiresAt()), nil
}

func (r *AdminAuthRepo) Logout(ctx context.Context, req *contractrpc.LogoutReq) error {
	_, err := r.userClient.Auth.Logout(ctx, &userv1.Logout_Req{AccessToken: req.AccessToken, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBSAdmin)})
	return err
}

func (r *AdminAuthRepo) GetAvatar(ctx context.Context, req *contractrpc.GetAvatarReq) (*model.Avatar, error) {
	resp, err := r.userClient.Account.AvatarAccount(ctx, &userv1.AvatarAccount_Req{Name: req.AccountName})
	if err != nil {
		return nil, err
	}
	rawBody := resp.GetRawBody()
	return &model.Avatar{Data: rawBody.GetData(), ContentType: rawBody.GetContentType()}, nil
}

func (r *AdminAuthRepo) tokenPair(accessToken string, refreshToken string, accessExpiresAt *timestamppb.Timestamp, refreshExpiresAt *timestamppb.Timestamp, sessionExpiresAt *timestamppb.Timestamp) *model.TokenPair {
	result := &model.TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}
	if accessExpiresAt != nil {
		result.AccessTokenExpiresAt = new(accessExpiresAt.AsTime())
	}
	if refreshExpiresAt != nil {
		result.RefreshTokenExpiresAt = new(refreshExpiresAt.AsTime())
	}
	if sessionExpiresAt != nil {
		result.SessionExpiresAt = new(sessionExpiresAt.AsTime())
	}
	return result
}
