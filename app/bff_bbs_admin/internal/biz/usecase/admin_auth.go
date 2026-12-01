package usecase

import (
	"context"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/repo"
)

type AdminAuthUsecase struct {
	repo repo.AdminAuthRepo
}

type AdminLoginReq struct {
	Account  string
	Password string
	Code     string
}

func NewAdminAuthUsecase(repo repo.AdminAuthRepo) *AdminAuthUsecase {
	return &AdminAuthUsecase{repo: repo}
}

func (u *AdminAuthUsecase) Login(ctx context.Context, req *AdminLoginReq) (*model.TokenPair, error) {
	return u.repo.Login(ctx, &repo.LoginReq{Account: req.Account, Password: req.Password, Code: req.Code})
}

type RefreshTokenReq struct{ RefreshToken string }
type LogoutReq struct{ AccessToken string }
type GetAvatarReq struct{ AccountName string }

func (u *AdminAuthUsecase) RefreshToken(ctx context.Context, req *RefreshTokenReq) (*model.TokenPair, error) {
	return u.repo.RefreshToken(ctx, &repo.RefreshTokenReq{RefreshToken: req.RefreshToken})
}

func (u *AdminAuthUsecase) Logout(ctx context.Context, req *LogoutReq) error {
	return u.repo.Logout(ctx, &repo.LogoutReq{AccessToken: req.AccessToken})
}

func (u *AdminAuthUsecase) GetAvatar(ctx context.Context, req *GetAvatarReq) (*model.Avatar, error) {
	return u.repo.GetAvatar(ctx, &repo.GetAvatarReq{AccountName: req.AccountName})
}
