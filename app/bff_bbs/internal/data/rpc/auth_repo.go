package rpc

import (
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	"common/pkg/server"
	userenum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"

	"bff_bbs/internal/enum"

	"github.com/mileusna/useragent"
)

var _ contractrpc.AuthRepo = (*AuthRepo)(nil)

type AuthRepo struct {
	userClient *rpc.UserClient
}

func NewAuthClient(
	userClient *rpc.UserClient,
) contractrpc.AuthRepo {
	return &AuthRepo{
		userClient: userClient,
	}
}

func (r *AuthRepo) CheckRegistrationAvailability(ctx context.Context, req *model.CheckRegistrationAvailabilityReq) (*model.CheckRegistrationAvailabilityResp, error) {
	resp, err := r.userClient.Auth.CheckRegistrationAvailability(ctx, &userv1.CheckRegistrationAvailability_Req{
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	})
	if err != nil {
		return nil, err
	}
	return &model.CheckRegistrationAvailabilityResp{
		NameAvailable:    resp.NameAvailable,
		EmailCanRegister: resp.EmailCanRegister,
		PhoneCanRegister: resp.PhoneCanRegister,
	}, nil
}

func (r *AuthRepo) StartPasswordReset(ctx context.Context, req *model.PasswordResetIdentifierReq) error {
	resetReq := &userv1.StartPasswordReset_Req{}
	if req.Email != "" {
		resetReq.Identifier = &userv1.StartPasswordReset_Req_Email{Email: req.Email}
	} else {
		resetReq.Identifier = &userv1.StartPasswordReset_Req_Phone{Phone: req.Phone}
	}
	_, err := r.userClient.Auth.StartPasswordReset(ctx, resetReq)
	return err
}

func (r *AuthRepo) CompletePasswordReset(ctx context.Context, req *model.CompletePasswordResetReq) error {
	resetReq := &userv1.CompletePasswordReset_Req{Code: req.Code, NewPassword: req.Password, TotpCode: req.TotpCode}
	if req.Email != "" {
		resetReq.Identifier = &userv1.CompletePasswordReset_Req_Email{Email: req.Email}
	} else {
		resetReq.Identifier = &userv1.CompletePasswordReset_Req_Phone{Phone: req.Phone}
	}
	_, err := r.userClient.Auth.CompletePasswordReset(ctx, resetReq)
	return err
}

func (r *AuthRepo) Register(ctx context.Context, req *contractrpc.RegisterReq) error {
	registerReq := &userv1.Register_Req{
		Type:     req.Type.ToUserProto(),
		Name:     req.Name,
		Password: req.Password,
		Nickname: req.Nickname,
	}
	switch req.Type {
	case enum.RegisterTypeEmail:
		registerReq.Credential = &userv1.Register_Req_EmailCredential_{
			EmailCredential: &userv1.Register_Req_EmailCredential{
				Email: req.Email,
				Code:  req.Code,
			},
		}
	case enum.RegisterTypePhone:
		registerReq.Credential = &userv1.Register_Req_PhoneCredential_{
			PhoneCredential: &userv1.Register_Req_PhoneCredential{
				Phone: req.Phone,
				Code:  req.Code,
			},
		}
	}
	_, err := r.userClient.Auth.Register(ctx, registerReq)
	return err
}

func (r *AuthRepo) Login(ctx context.Context, req *contractrpc.LoginReq) (*contractrpc.LoginResp, error) {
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

	loginReq := &userv1.Login_Req{
		Type:  req.Type.ToUserProto(),
		Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBS),
		Client: &userv1.Login_Req_ClientInfo{
			Ip:             server.ClientIP(ctx),
			UserAgent:      uaRaw,
			ClientType:     userenum.ClientType_CLIENT_TYPE_WEB,
			DeviceType:     deviceType,
			OsName:         ua.OS,
			OsVersion:      ua.OSVersion,
			BrowserName:    ua.Name,
			BrowserVersion: ua.Version,
			AppName:        server.GetHeader(ctx, constant.HeaderBassAppName),
			AppVersion:     server.GetHeader(ctx, constant.HeaderBassAppVersion),
		},
	}
	switch req.Type {
	case enum.LoginTypePassword:
		loginReq.Credential = &userv1.Login_Req_PasswordCredential_{
			PasswordCredential: &userv1.Login_Req_PasswordCredential{
				Account:  req.Account,
				Password: req.Password,
				Code:     req.Code,
			},
		}
	case enum.LoginTypeEmail:
		loginReq.Credential = &userv1.Login_Req_EmailCredential_{
			EmailCredential: &userv1.Login_Req_EmailCredential{
				Email: req.Email,
				Code:  req.Code,
			},
		}
	case enum.LoginTypePhone:
		loginReq.Credential = &userv1.Login_Req_PhoneCredential_{
			PhoneCredential: &userv1.Login_Req_PhoneCredential{
				Phone: req.Phone,
				Code:  req.Code,
			},
		}
	}

	reply, err := r.userClient.Auth.Login(ctx, loginReq)
	if err != nil {
		return nil, err
	}

	var account *model.Account
	if reply.GetAccount() != nil {
		account = &model.Account{}
		if basic := reply.GetAccount().GetBasic(); basic != nil {
			account.Profile = &model.AccountProfile{
				ID:            basic.GetId(),
				Name:          basic.GetName(),
				Nickname:      basic.Nickname,
				URL:           basic.Url,
				AvatarAssetID: basic.AvatarAssetId,
				Introduction:  basic.Introduction,
				Status:        int32(basic.GetStatus()),
				MBTI:          basic.Mbti,
				FollowCount:   basic.FollowCount,
				FollowerCount: basic.FollowerCount,
			}
			if basic.GetCreatedAt() != nil {
				account.Profile.CreatedAt = new(basic.GetCreatedAt().AsTime())
			}
			if basic.GetUpdatedAt() != nil {
				account.Profile.UpdatedAt = new(basic.GetUpdatedAt().AsTime())
			}
		}
		if contact := reply.GetAccount().GetContact(); contact != nil {
			account.Contact = &model.AccountContact{
				UserID: contact.GetUserId(),
				Email:  contact.Email,
				Phone:  contact.Phone,
			}
		}
	}

	token := contractrpc.TokenResp{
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
	return &contractrpc.LoginResp{
		Token:   token,
		Account: account,
	}, nil
}

func (r *AuthRepo) RefreshToken(ctx context.Context, refreshToken string) (*contractrpc.TokenResp, error) {
	reply, err := r.userClient.Auth.RefreshToken(ctx, &userv1.RefreshToken_Req{
		RefreshToken: refreshToken,
		Realm:        commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBS),
	})
	if err != nil {
		return nil, err
	}
	token := &contractrpc.TokenResp{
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
	return token, nil
}

func (r *AuthRepo) Logout(ctx context.Context, accessToken string) error {
	_, err := r.userClient.Auth.Logout(ctx, &userv1.Logout_Req{
		AccessToken: accessToken,
		Realm:       commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBS),
	})
	return err
}

func (r *AuthRepo) CancelAccount(ctx context.Context, req *contractrpc.CancelAccountReq) error {
	_, err := r.userClient.Auth.CancelAccount(ctx, &userv1.CancelAccount_Req{
		UserId:   req.UserID,
		Password: req.Password,
		Code:     req.Code,
	})
	return err
}
