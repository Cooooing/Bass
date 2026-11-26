package repo

import (
	"context"
	"time"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/enum"
)

type AuthRepo interface {
	CheckRegistrationAvailability(ctx context.Context, req *model.CheckRegistrationAvailabilityReq) (*model.CheckRegistrationAvailabilityResp, error)
	StartPasswordReset(ctx context.Context, req *model.PasswordResetIdentifierReq) error
	CompletePasswordReset(ctx context.Context, req *model.CompletePasswordResetReq) error
	Register(ctx context.Context, req *RegisterReq) error
	Login(ctx context.Context, req *LoginReq) (*LoginResp, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenResp, error)
	Logout(ctx context.Context, accessToken string) error
	CancelAccount(ctx context.Context, req *CancelAccountReq) error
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
type LoginReq struct {
	Type     enum.LoginType
	Account  string
	Password string
	Email    string
	Phone    string
	Code     string
}

type TokenResp struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	SessionExpiresAt      *time.Time
}

type LoginResp struct {
	Token   TokenResp
	Account *model.Account
}
type CancelAccountReq struct {
	UserID   int64
	Password string
	Code     string
}
