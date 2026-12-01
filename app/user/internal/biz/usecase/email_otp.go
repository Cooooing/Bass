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

type EmailOtpUsecase struct {
	logger                      *slog.Logger
	conf                        *config.Bootstrap
	authCacheRepo               contractcache.AuthCacheRepo
	outboxRepo                  contractrepository.OutboxEventRepo
	outboxUsecase               *OutboxUsecase
	notificationRateLimitClient contractrpc.NotificationRateLimitClient
}

func NewEmailOtpUsecase(
	logger *slog.Logger,
	conf *config.Bootstrap,
	authCacheRepo contractcache.AuthCacheRepo,
	outboxRepo contractrepository.OutboxEventRepo,
	outboxUsecase *OutboxUsecase,
	notificationRateLimitClient contractrpc.NotificationRateLimitClient,
) *EmailOtpUsecase {
	return &EmailOtpUsecase{
		logger:                      logger,
		conf:                        conf,
		authCacheRepo:               authCacheRepo,
		outboxRepo:                  outboxRepo,
		outboxUsecase:               outboxUsecase,
		notificationRateLimitClient: notificationRateLimitClient,
	}
}

type SendEmailOtpReq struct {
	UserID  *int64
	Email   string
	Purpose enum.VerificationPurpose
}

type SendEmailOtpResp struct {
	Code string
}

func (u *EmailOtpUsecase) SendEmailOtp(ctx context.Context, req *SendEmailOtpReq) (*SendEmailOtpResp, error) {
	if req == nil || !u.isVerificationPurpose(req.Purpose) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	rateLimitState, err := u.notificationRateLimitClient.CheckEmail(ctx, email)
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
		Type:    enum.VerificationTypeEmail,
		Purpose: req.Purpose,
		Account: email,
		UserID:  req.UserID,
	}
	if err := u.authCacheRepo.SaveCode(ctx, &model.VerificationCode{
		Type:        enum.VerificationTypeEmail,
		Purpose:     req.Purpose,
		Account:     email,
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
			Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_EMAIL_VERIFICATION_CODE,
			Payload: &commonevent.Event_UserEmailVerificationCode{
				UserEmailVerificationCode: &commonevent.UserEmailVerificationCodePayload{
					Email:          email,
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
	return &SendEmailOtpResp{
		Code: code,
	}, nil
}

type VerifyEmailOtpReq struct {
	UserID  *int64
	Email   string
	Code    string
	Purpose enum.VerificationPurpose
}

func (u *EmailOtpUsecase) VerifyEmailOtp(ctx context.Context, req *VerifyEmailOtpReq) error {
	if req == nil || !u.isVerificationPurpose(req.Purpose) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	key := &contractcache.VerificationCodeKeyReq{
		Type:    enum.VerificationTypeEmail,
		Purpose: req.Purpose,
		Account: email,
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

func (*EmailOtpUsecase) isVerificationPurpose(purpose enum.VerificationPurpose) bool {
	_, ok := enum.VerificationPurposeMap.ToProto(purpose)
	return ok
}
