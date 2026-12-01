package rpc

import (
	"common/pkg/client/rpc"
	commonenum "common/pkg/enum"
	"common/pkg/server"
	userenum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"
	"context"
	"crypto/sha256"
	"encoding/hex"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"

	"github.com/mileusna/useragent"
)

var _ contractrpc.AuthRepo = (*AuthRepo)(nil)

type AuthRepo struct {
	userClient *rpc.UserClient
}

func NewAuthRepo(
	userClient *rpc.UserClient,
) contractrpc.AuthRepo {
	return &AuthRepo{
		userClient: userClient,
	}
}

func (r *AuthRepo) Register(ctx context.Context, req *contractrpc.RegisterReq) error {
	sum := sha256.Sum256([]byte(req.Email))
	_, err := r.userClient.Auth.Register(ctx, &userv1.Register_Req{
		Type:     userenum.RegisterType_REGISTER_TYPE_EMAIL,
		Name:     "idle_" + hex.EncodeToString(sum[:])[:20],
		Password: req.Password,
		SkipOtp:  true,
		Credential: &userv1.Register_Req_EmailCredential_{
			EmailCredential: &userv1.Register_Req_EmailCredential{
				Email: req.Email,
			},
		},
	})
	return err
}

func (r *AuthRepo) Login(ctx context.Context, req *contractrpc.LoginReq) (*model.LoginToken, error) {
	uaRaw := server.GetHeader(ctx, "User-Agent")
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
	reply, err := r.userClient.Auth.Login(ctx, &userv1.Login_Req{
		Type:    userenum.LoginType_LOGIN_TYPE_PASSWORD,
		Realm:   commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmGameIdle),
		SkipOtp: true,
		Client: &userv1.Login_Req_ClientInfo{
			Ip:             server.ClientIP(ctx),
			UserAgent:      uaRaw,
			ClientType:     userenum.ClientType_CLIENT_TYPE_WEB,
			DeviceType:     deviceType,
			OsName:         ua.OS,
			OsVersion:      ua.OSVersion,
			BrowserName:    ua.Name,
			BrowserVersion: ua.Version,
		},
		Credential: &userv1.Login_Req_PasswordCredential_{
			PasswordCredential: &userv1.Login_Req_PasswordCredential{
				Account:  req.Email,
				Password: req.Password,
			},
		},
	})
	if err != nil {
		return nil, err
	}
	token := &model.LoginToken{
		AccessToken:  reply.GetAccessToken(),
		RefreshToken: reply.GetRefreshToken(),
	}
	if reply.GetAccessTokenExpiresAt() != nil {
		token.AccessTokenExpiresAt = new(reply.GetAccessTokenExpiresAt().AsTime())
	}
	if reply.GetRefreshTokenExpiresAt() != nil {
		token.RefreshTokenExpiresAt = new(reply.GetRefreshTokenExpiresAt().AsTime())
	}
	if reply.GetSessionExpiresAt() != nil {
		token.SessionExpiresAt = new(reply.GetSessionExpiresAt().AsTime())
	}
	if account := reply.GetAccount(); account != nil && account.GetBasic() != nil {
		basic := account.GetBasic()
		token.UserID = basic.GetId()
		token.Name = basic.GetName()
		token.Nickname = basic.GetNickname()
	}
	return token, nil
}
