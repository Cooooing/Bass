package rpc

import (
	"common/pkg/client/rpc"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.OtpClient = (*OtpClient)(nil)

type OtpClient struct {
	userClient *rpc.UserClient
}

func NewOtpClient(
	userClient *rpc.UserClient,
) contractrpc.OtpClient {
	return &OtpClient{
		userClient: userClient,
	}
}

func (r *OtpClient) BeginEnableTotp(ctx context.Context, req *contractrpc.BeginEnableTotpReq) (*contractrpc.BeginEnableTotpResp, error) {
	reply, err := r.userClient.Otp.BeginEnableTotp(ctx, &userv1.BeginEnableTotp_Req{
		UserId:      req.UserID,
		AccountName: req.AccountName,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.BeginEnableTotpResp{
		URL:    reply.GetUrl(),
		QRCode: reply.GetQrCode(),
	}, nil
}

func (r *OtpClient) ConfirmEnableTotp(ctx context.Context, req *contractrpc.ConfirmEnableTotpReq) error {
	_, err := r.userClient.Otp.ConfirmEnableTotp(ctx, &userv1.ConfirmEnableTotp_Req{
		UserId: req.UserID,
		Code:   req.Code,
	})
	return err
}

func (r *OtpClient) DisableTotp(ctx context.Context, req *contractrpc.DisableTotpReq) error {
	_, err := r.userClient.Otp.DisableTotp(ctx, &userv1.DisableTotp_Req{
		UserId: req.UserID,
		Code:   req.Code,
	})
	return err
}

func (r *OtpClient) GetCurrentTotp(ctx context.Context, userID int64) (*contractrpc.Totp, error) {
	reply, err := r.userClient.Otp.GetTotp(ctx, &userv1.GetTotp_Req{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	totpSetting := reply.GetTotp()
	if totpSetting == nil {
		return nil, nil
	}
	out := &contractrpc.Totp{
		UserID: totpSetting.GetUserId(),
		Enable: totpSetting.GetEnable(),
	}
	if totpSetting.GetEnableTime() != nil {
		out.EnableTime = new(totpSetting.GetEnableTime().AsTime())
	}
	return out, nil
}

func (r *OtpClient) SendEmailOtp(ctx context.Context, req *contractrpc.SendEmailOtpReq) (*contractrpc.OtpCodeResp, error) {
	reply, err := r.userClient.Otp.SendEmailOtp(ctx, &userv1.SendEmailOtp_Req{
		Email:   req.Email,
		UserId:  req.UserID,
		Purpose: req.Purpose,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.OtpCodeResp{
		Code: reply.GetCode(),
	}, nil
}

func (r *OtpClient) SendPhoneOtp(ctx context.Context, req *contractrpc.SendPhoneOtpReq) (*contractrpc.OtpCodeResp, error) {
	reply, err := r.userClient.Otp.SendPhoneOtp(ctx, &userv1.SendPhoneOtp_Req{
		Phone:   req.Phone,
		UserId:  req.UserID,
		Purpose: req.Purpose,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.OtpCodeResp{
		Code: reply.GetCode(),
	}, nil
}
