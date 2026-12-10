package rpc

import (
	"context"

	"bff_bbs_admin/internal/biz/model"
)

type AdminAuthRepo interface {
	Login(ctx context.Context, req *LoginReq) (*model.TokenPair, error)
	RefreshToken(ctx context.Context, req *RefreshTokenReq) (*model.TokenPair, error)
	Logout(ctx context.Context, req *LogoutReq) error
	GetAvatar(ctx context.Context, req *GetAvatarReq) (*model.Avatar, error)
}

type LoginReq struct {
	Account  string
	Password string
	Code     string
}

type RefreshTokenReq struct {
	RefreshToken string
}
type LogoutReq struct{ AccessToken string }
type GetAvatarReq struct{ AccountName string }
