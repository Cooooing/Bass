package usecase

import (
	"context"
	"time"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/enum"
)

type AuthUsecase struct {
	authRepo    contractrpc.AuthRepo
	assetClient contractrpc.AssetClient
}

func NewAuthUsecase(
	authRepo contractrpc.AuthRepo,
	assetClient contractrpc.AssetClient,
) *AuthUsecase {
	return &AuthUsecase{
		authRepo:    authRepo,
		assetClient: assetClient,
	}
}

func (u *AuthUsecase) CheckRegistrationAvailability(ctx context.Context, req *model.CheckRegistrationAvailabilityReq) (*model.CheckRegistrationAvailabilityResp, error) {
	return u.authRepo.CheckRegistrationAvailability(ctx, req)
}

func (u *AuthUsecase) StartPasswordReset(ctx context.Context, req *model.PasswordResetIdentifierReq) error {
	return u.authRepo.StartPasswordReset(ctx, req)
}

func (u *AuthUsecase) CompletePasswordReset(ctx context.Context, req *model.CompletePasswordResetReq) error {
	return u.authRepo.CompletePasswordReset(ctx, req)
}

type RegisterReq struct {
	Type     enum.RegisterType
	Name     string
	Password string
	Nickname *string
	Email    string
	Phone    string
	Code     string
}

func (u *AuthUsecase) Register(ctx context.Context, req *RegisterReq) error {
	return u.authRepo.Register(ctx, &contractrpc.RegisterReq{
		Type:     req.Type,
		Name:     req.Name,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Code:     req.Code,
	})
}

type LoginReq struct {
	Type     enum.LoginType
	Account  string
	Password string
	Email    string
	Phone    string
	Code     string
}
type LoginResp struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	SessionExpiresAt      *time.Time
	Account               *model.Account
}

func (u *AuthUsecase) Login(ctx context.Context, req *LoginReq) (*LoginResp, error) {
	reply, err := u.authRepo.Login(ctx, &contractrpc.LoginReq{
		Type:     req.Type,
		Account:  req.Account,
		Password: req.Password,
		Email:    req.Email,
		Phone:    req.Phone,
		Code:     req.Code,
	})
	if err != nil {
		return nil, err
	}
	var account *model.Account
	if reply.Account != nil {
		account = &model.Account{}
		if profile := reply.Account.Profile; profile != nil {
			account.Profile = &model.AccountProfile{
				ID:            profile.ID,
				Name:          profile.Name,
				Nickname:      profile.Nickname,
				URL:           profile.URL,
				AvatarURL:     profile.AvatarURL,
				AvatarAssetID: profile.AvatarAssetID,
				Introduction:  profile.Introduction,
				Status:        profile.Status,
				MBTI:          profile.MBTI,
				FollowCount:   profile.FollowCount,
				FollowerCount: profile.FollowerCount,
				CreatedAt:     profile.CreatedAt,
				UpdatedAt:     profile.UpdatedAt,
			}
		}
		if contact := reply.Account.Contact; contact != nil {
			account.Contact = &model.AccountContact{
				UserID: contact.UserID,
				Email:  contact.Email,
				Phone:  contact.Phone,
			}
		}
	}
	if account != nil && account.Profile != nil {
		avatarURL := "/v1/user/account/avatar?name=" + account.Profile.Name
		if account.Profile.AvatarAssetID != nil && *account.Profile.AvatarAssetID > 0 && u.assetClient != nil {
			asset, err := u.assetClient.Get(ctx, *account.Profile.AvatarAssetID)
			if err != nil {
				return nil, err
			}
			if asset != nil && asset.URL != "" {
				avatarURL = asset.URL
			}
		}
		account.Profile.AvatarURL = &avatarURL
	}
	return &LoginResp{
		AccessToken:           reply.Token.AccessToken,
		RefreshToken:          reply.Token.RefreshToken,
		AccessTokenExpiresAt:  reply.Token.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: reply.Token.RefreshTokenExpiresAt,
		SessionExpiresAt:      reply.Token.SessionExpiresAt,
		Account:               account,
	}, nil
}

type RefreshTokenResp struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	SessionExpiresAt      *time.Time
}

func (u *AuthUsecase) RefreshToken(ctx context.Context, refreshToken string) (*RefreshTokenResp, error) {
	reply, err := u.authRepo.RefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	return &RefreshTokenResp{
		AccessToken:           reply.AccessToken,
		RefreshToken:          reply.RefreshToken,
		AccessTokenExpiresAt:  reply.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: reply.RefreshTokenExpiresAt,
		SessionExpiresAt:      reply.SessionExpiresAt,
	}, nil
}

func (u *AuthUsecase) Logout(ctx context.Context, accessToken string) error {
	return u.authRepo.Logout(ctx, accessToken)
}

func (u *AuthUsecase) CancelAccount(ctx context.Context, userID int64, password string, code string) error {
	return u.authRepo.CancelAccount(ctx, &contractrpc.CancelAccountReq{
		UserID:   userID,
		Password: password,
		Code:     code,
	})
}
