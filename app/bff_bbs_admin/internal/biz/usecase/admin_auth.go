package usecase

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"bff_bbs_admin/internal/biz/model"
)

type AdminAuthUsecase struct {
	repo contractrpc.AdminAuthRepo
}

type AdminLoginReq struct {
	Account  string
	Password string
	Code     string
}

func NewAdminAuthUsecase(repo contractrpc.AdminAuthRepo) *AdminAuthUsecase {
	return &AdminAuthUsecase{repo: repo}
}

func (u *AdminAuthUsecase) Login(ctx context.Context, req *AdminLoginReq) (*model.TokenPair, error) {
	return u.repo.Login(ctx, &contractrpc.LoginReq{Account: req.Account, Password: req.Password, Code: req.Code})
}

type RefreshTokenReq struct{ RefreshToken string }
type LogoutReq struct{ AccessToken string }
type GetAvatarReq struct{ AccountName string }

func (u *AdminAuthUsecase) RefreshToken(ctx context.Context, req *RefreshTokenReq) (*model.TokenPair, error) {
	return u.repo.RefreshToken(ctx, &contractrpc.RefreshTokenReq{RefreshToken: req.RefreshToken})
}

func (u *AdminAuthUsecase) Logout(ctx context.Context, req *LogoutReq) error {
	return u.repo.Logout(ctx, &contractrpc.LogoutReq{AccessToken: req.AccessToken})
}

func (u *AdminAuthUsecase) GetAvatar(ctx context.Context, req *GetAvatarReq) (*model.Avatar, error) {
	return u.repo.GetAvatar(ctx, &contractrpc.GetAvatarReq{AccountName: req.AccountName})
}
