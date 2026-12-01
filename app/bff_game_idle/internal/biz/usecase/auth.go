package usecase

import (
	"context"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

type AuthUsecase struct {
	authRepo contractrpc.AuthRepo
}

func NewAuthUsecase(
	authRepo contractrpc.AuthRepo,
) *AuthUsecase {
	return &AuthUsecase{
		authRepo: authRepo,
	}
}

type RegisterReq struct {
	Password string
	Email    string
}

func (u *AuthUsecase) Register(ctx context.Context, req *RegisterReq) error {
	return u.authRepo.Register(ctx, &contractrpc.RegisterReq{
		Password: req.Password,
		Email:    req.Email,
	})
}

type LoginReq struct {
	Email    string
	Password string
}

func (u *AuthUsecase) Login(ctx context.Context, req *LoginReq) (*model.LoginToken, error) {
	return u.authRepo.Login(ctx, &contractrpc.LoginReq{
		Email:    req.Email,
		Password: req.Password,
	})
}
