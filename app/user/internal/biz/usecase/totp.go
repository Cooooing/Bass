package usecase

import (
	"bytes"
	"common/pkg/apperror"
	"common/pkg/constant"
	utilent "common/pkg/util/ent"
	commonevent "common/proto/gen/common/enums/event/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"log/slog"
	"time"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"image/png"

	"user/internal/biz/model"
	"user/internal/config"

	"github.com/pquerna/otp/totp"
)

type TotpUsecase struct {
	logger          *slog.Logger
	conf            *config.Bootstrap
	totpSecretCache contractcache.TotpSecretCache
	tx              utilent.TxFunc
	totpRepo        contractrepository.TotpRepo
	outboxRepo      contractrepository.OutboxEventRepo
	outboxUsecase   *OutboxUsecase
}

func NewTotpUsecase(
	logger *slog.Logger,
	conf *config.Bootstrap,
	totpSecretCache contractcache.TotpSecretCache,
	tx utilent.TxFunc,
	totpRepo contractrepository.TotpRepo,
	outboxRepo contractrepository.OutboxEventRepo,
	outboxUsecase *OutboxUsecase,
) (*TotpUsecase, error) {
	return &TotpUsecase{
		logger:          logger,
		conf:            conf,
		totpSecretCache: totpSecretCache,
		tx:              tx,
		totpRepo:        totpRepo,
		outboxRepo:      outboxRepo,
		outboxUsecase:   outboxUsecase,
	}, nil
}

func (u *TotpUsecase) GetByUserID(ctx context.Context, userID int64) (*model.Totp, error) {
	return u.totpRepo.Get(ctx, &contractrepository.TotpGetReq{
		UserID: &userID,
	})
}

type ValidateTotpByUserIDReq struct {
	UserID int64
	Code   string
}

func (u *TotpUsecase) ValidateByUserID(ctx context.Context, req *ValidateTotpByUserIDReq) (bool, error) {
	row, err := u.totpRepo.Get(ctx, &contractrepository.TotpGetReq{
		UserID: &req.UserID,
	})
	if err != nil {
		return false, err
	}
	if row == nil || !row.Enable || row.Secret == "" {
		return false, nil
	}
	return totp.Validate(req.Code, row.Secret), nil
}

type BeginEnableTotpReq struct {
	UserID      int64
	AccountName string
}

type BeginEnableTotpResp struct {
	URL    string
	QRCode []byte
}

func (u *TotpUsecase) BeginEnable(ctx context.Context, req *BeginEnableTotpReq) (*BeginEnableTotpResp, error) {
	row, err := u.totpRepo.Get(ctx, &contractrepository.TotpGetReq{
		UserID: &req.UserID,
	})
	if err != nil {
		return nil, err
	}

	if row != nil && row.Enable {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_ALREADY_ENABLED)
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      u.conf.GetBusiness().GetApp(),
		AccountName: req.AccountName,
	})
	if err != nil {
		return nil, err
	}
	ttl := 5 * time.Minute
	if configuredTTL := u.conf.GetBusiness().GetAuth().GetTotp().GetTemporarySecretTtl(); configuredTTL != nil && configuredTTL.AsDuration() > 0 {
		ttl = configuredTTL.AsDuration()
	}
	if err = u.totpSecretCache.Save(ctx, &contractcache.TotpSecretCacheSaveReq{
		UserID: req.UserID,
		Secret: key.Secret(),
		TTL:    ttl,
	}); err != nil {
		return nil, err
	}

	image, err := key.Image(256, 256)
	if err != nil {
		return nil, err
	}
	buf := &bytes.Buffer{}
	if err = png.Encode(buf, image); err != nil {
		return nil, err
	}
	return &BeginEnableTotpResp{
		URL:    key.URL(),
		QRCode: buf.Bytes(),
	}, nil
}

type CheckEnableTotpCodeReq struct {
	UserID int64
	Code   string
}

func (u *TotpUsecase) CheckEnableCode(ctx context.Context, req *CheckEnableTotpCodeReq) (bool, error) {
	secret, err := u.totpSecretCache.Get(ctx, req.UserID)
	if err != nil {
		return false, err
	}
	return totp.Validate(req.Code, secret), nil
}

type DisableTotpReq struct {
	UserID int64
	Code   string
}

func (u *TotpUsecase) Disable(ctx context.Context, req *DisableTotpReq) error {
	row, err := u.totpRepo.Get(ctx, &contractrepository.TotpGetReq{
		UserID: &req.UserID,
	})
	if err != nil {
		return err
	}

	if row == nil || !row.Enable {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_ALREADY_DISABLED)
	}
	if !totp.Validate(req.Code, row.Secret) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_CODE_INVALID)
	}

	var outboxEvent *model.OutboxEvent
	err = u.tx(ctx, func(ctx context.Context) error {
		if _, err := u.totpRepo.DisableByUserID(ctx, req.UserID); err != nil {
			return err
		}
		outboxEvent, err = u.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_TOTP_DISABLE,
				Payload: &commonevent.Event_UserTotpDisable{
					UserTotpDisable: &commonevent.UserTotpDisablePayload{
						UserId: req.UserID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := u.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			u.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type ConfirmEnableTotpReq struct {
	UserID int64
	Code   string
}

func (u *TotpUsecase) ConfirmEnable(ctx context.Context, req *ConfirmEnableTotpReq) error {
	secret, err := u.totpSecretCache.Get(ctx, req.UserID)
	if err != nil {
		return err
	}
	if !totp.Validate(req.Code, secret) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_CODE_INVALID)
	}

	var outboxEvent *model.OutboxEvent
	err = u.tx(ctx, func(ctx context.Context) error {
		if _, err = u.totpRepo.UpsertEnabledByUserID(ctx, &contractrepository.TotpUpsertEnabledByUserIDReq{
			UserID: req.UserID,
			Secret: secret,
		}); err != nil {
			return err
		}
		outboxEvent, err = u.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_TOTP_ENABLE,
				Payload: &commonevent.Event_UserTotpEnable{
					UserTotpEnable: &commonevent.UserTotpEnablePayload{
						UserId: req.UserID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := u.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			u.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}
