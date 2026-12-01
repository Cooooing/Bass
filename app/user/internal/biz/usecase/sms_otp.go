package usecase

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	"common/pkg/util/str"
	commonevent "common/proto/gen/common/enums/event/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"log/slog"
	"strings"
	"time"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"
	contractrpc "user/internal/biz/contract/rpc"

	"user/internal/biz/model"
	"user/internal/config"
	"user/internal/enum"
)

type SmsOtpUsecase struct {
	logger                      *slog.Logger
	conf                        *config.Bootstrap
	authCacheRepo               contractcache.AuthCacheRepo
	outboxRepo                  contractrepository.OutboxEventRepo
	outboxUsecase               *OutboxUsecase
	emailOtpUsecase             *EmailOtpUsecase
	notificationRateLimitClient contractrpc.NotificationRateLimitClient
}

func NewSmsOtpUsecase(
	logger *slog.Logger,
	conf *config.Bootstrap,
	authCacheRepo contractcache.AuthCacheRepo,
	outboxRepo contractrepository.OutboxEventRepo,
	outboxUsecase *OutboxUsecase,
	emailOtpUsecase *EmailOtpUsecase,
	notificationRateLimitClient contractrpc.NotificationRateLimitClient,
) *SmsOtpUsecase {
	return &SmsOtpUsecase{
		logger:                      logger,
		conf:                        conf,
		authCacheRepo:               authCacheRepo,
		outboxRepo:                  outboxRepo,
		outboxUsecase:               outboxUsecase,
		emailOtpUsecase:             emailOtpUsecase,
		notificationRateLimitClient: notificationRateLimitClient,
	}
}

type SendPhoneOtpReq struct {
	UserID  *int64
	Phone   string
	Purpose enum.VerificationPurpose
}

type SendPhoneOtpResp struct {
	Code string
}

func (u *SmsOtpUsecase) SendPhoneOtp(ctx context.Context, req *SendPhoneOtpReq) (*SendPhoneOtpResp, error) {
	if req == nil || !u.emailOtpUsecase.isVerificationPurpose(req.Purpose) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	phone := strings.TrimSpace(req.Phone)

	rateLimitState, err := u.notificationRateLimitClient.CheckPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if rateLimitState != nil && rateLimitState.Limited {
		return nil, apperror.New(
			cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_SEND_TOO_FREQUENT,
			apperror.WithData(&cerrors.RetryAfterErrorData{
				RetryAfterSeconds: rateLimitState.RetryAfterSeconds,
			}),
		)
	}

	verificationCodeConf := u.conf.GetBusiness().GetAuth().GetVerificationCode()
	codeTTL := 5 * time.Minute
	if verificationCodeConf.GetCodeTtl() != nil && verificationCodeConf.GetCodeTtl().AsDuration() > 0 {
		codeTTL = verificationCodeConf.GetCodeTtl().AsDuration()
	}
	maxAttempts := verificationCodeConf.GetMaxAttempts()
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	now := time.Now()
	code, err := str.RandStr(6, true, true, true, false)
	if err != nil {
		return nil, err
	}
	key := &contractcache.VerificationCodeKeyReq{
		Type:    enum.VerificationTypePhone,
		Purpose: req.Purpose,
		Account: phone,
		UserID:  req.UserID,
	}
	if err := u.authCacheRepo.SaveCode(ctx, &model.VerificationCode{
		Type:        enum.VerificationTypePhone,
		Purpose:     req.Purpose,
		Account:     phone,
		UserID:      req.UserID,
		Code:        code,
		MaxAttempts: maxAttempts,
		CreatedAt:   new(now),
		ExpiresAt:   new(now.Add(codeTTL)),
	}, codeTTL); err != nil {
		return nil, err
	}
	outboxEvent, err := u.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
		Event: &commonevent.Event{
			Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_PHONE_VERIFICATION_CODE,
			Payload: &commonevent.Event_UserPhoneVerificationCode{
				UserPhoneVerificationCode: &commonevent.UserPhoneVerificationCodePayload{
					Phone:          phone,
					Code:           code,
					ExpiresSeconds: int64(codeTTL.Seconds()),
				},
			},
		},
	})
	if err != nil {
		_ = u.authCacheRepo.DeleteCode(ctx, key)
		return nil, err
	}
	if outboxEvent != nil {
		if _, err := u.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			u.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return &SendPhoneOtpResp{
		Code: code,
	}, nil
}

type VerifyPhoneOtpReq struct {
	UserID  *int64
	Phone   string
	Code    string
	Purpose enum.VerificationPurpose
}

func (u *SmsOtpUsecase) VerifyPhoneOtp(ctx context.Context, req *VerifyPhoneOtpReq) error {
	if req == nil || !u.emailOtpUsecase.isVerificationPurpose(req.Purpose) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	phone := strings.TrimSpace(req.Phone)
	key := &contractcache.VerificationCodeKeyReq{
		Type:    enum.VerificationTypePhone,
		Purpose: req.Purpose,
		Account: phone,
		UserID:  req.UserID,
	}
	consumed, err := u.authCacheRepo.ConsumeCode(ctx, key, req.Code)
	if err != nil {
		return err
	}
	if !consumed {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID_OR_EXPIRED)
	}
	return nil
}
