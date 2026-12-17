package usecase

import (
	"bytes"
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"common/pkg/util/str"
	commonerrors "common/proto/gen/common/errors/v1"
	"context"
	"fmt"
	"log/slog"
	"strings"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"image/png"

	"user/internal/biz/model"
	"user/internal/config"
	"user/internal/enum"

	"github.com/MuhammadSaim/goavatar"
)

type AccountUsecase struct {
	conf            *config.Bootstrap
	tx              utilent.TxFunc
	accountRepo     contractrepository.AccountRepo
	preferencesRepo contractrepository.PreferencesRepo
	authCacheRepo   contractcache.AuthCacheRepo
	loginLogRepo    contractrepository.LoginLogRepo
	emailOtpUsecase *EmailOtpUsecase
	smsOtpUsecase   *SmsOtpUsecase
}

type EnsureAccountReq struct {
	Name     string
	Password string
}

func NewAccountUsecase(
	conf *config.Bootstrap,
	logger *slog.Logger,
	tx utilent.TxFunc,
	accountRepo contractrepository.AccountRepo,
	preferencesRepo contractrepository.PreferencesRepo,
	authCacheRepo contractcache.AuthCacheRepo,
	loginLogRepo contractrepository.LoginLogRepo,
	emailOtpUsecase *EmailOtpUsecase,
	smsOtpUsecase *SmsOtpUsecase,
) (*AccountUsecase, error) {
	return &AccountUsecase{
		conf:            conf,
		tx:              tx,
		accountRepo:     accountRepo,
		preferencesRepo: preferencesRepo,
		authCacheRepo:   authCacheRepo,
		loginLogRepo:    loginLogRepo,
		emailOtpUsecase: emailOtpUsecase,
		smsOtpUsecase:   smsOtpUsecase,
	}, nil
}

func (s *AccountUsecase) GetByUserID(ctx context.Context, userID int64) (*model.Account, error) {
	return s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(userID),
	})
}

func (s *AccountUsecase) EnsureAccount(ctx context.Context, req *EnsureAccountReq) (int64, error) {
	if req == nil || strings.TrimSpace(req.Name) == "" {
		return 0, apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{ExactName: &name})
	if err == nil && account != nil {
		if account.Status == nil || *account.Status != enum.AccountStatusNormal {
			return 0, fmt.Errorf("configured account %q is not in normal status", name)
		}
		if !str.VerifyPassword(account.Password, req.Password) {
			return 0, apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
		}
		return account.ID, nil
	}
	if err != nil {
		if code, ok := apperror.BusinessCode(err); !ok || code != commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
			return 0, err
		}
	}
	if strings.TrimSpace(req.Password) == "" {
		return 0, apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	hash, err := str.HashPassword(req.Password)
	if err != nil {
		return 0, err
	}
	created, err := s.accountRepo.Create(ctx, &model.Account{Name: name, Password: hash})
	if err == nil {
		return created.ID, nil
	}
	return 0, err
}

func (s *AccountUsecase) GetByName(ctx context.Context, name string) (*model.Account, error) {
	return s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{ExactName: &name})
}

func (s *AccountUsecase) LastSuccessLogin(ctx context.Context, userID int64) (*model.LoginLog, error) {
	return s.loginLogRepo.Get(ctx, &contractrepository.LoginLogGetReq{UserID: &userID, LastSuccess: true})
}

func (s *AccountUsecase) CheckAvailability(ctx context.Context, availability *model.AccountAvailability) (*model.AccountAvailability, error) {
	if availability == nil {
		return &model.AccountAvailability{}, nil
	}
	result := &model.AccountAvailability{
		Name:  availability.Name,
		Email: availability.Email,
		Phone: availability.Phone,
	}
	var exists bool
	var err error
	if availability.Name != nil {
		exists, err = s.accountRepo.ExistsByAccount(ctx, *availability.Name)
		if err != nil {
			return nil, err
		}
		result.NameAvailable = !exists
	}
	if availability.Email != nil {
		exists, err = s.accountRepo.ExistsByAccount(ctx, *availability.Email)
		if err != nil {
			return nil, err
		}
		result.EmailAvailable = !exists
	}
	if availability.Phone != nil {
		exists, err = s.accountRepo.ExistsByAccount(ctx, *availability.Phone)
		if err != nil {
			return nil, err
		}
		result.PhoneAvailable = !exists
	}
	return result, nil
}

func (s *AccountUsecase) List(ctx context.Context, query *model.AccountListQuery) ([]*model.Account, error) {
	return s.accountRepo.List(ctx, s.accountGetRequest(query))
}

func (s *AccountUsecase) Map(ctx context.Context, query *model.AccountListQuery) (map[int64]*model.Account, error) {
	return s.accountRepo.Map(ctx, s.accountGetRequest(query))
}

func (*AccountUsecase) accountGetRequest(query *model.AccountListQuery) *contractrepository.AccountGetReq {
	if query == nil {
		return &contractrepository.AccountGetReq{}
	}
	return &contractrepository.AccountGetReq{
		UserIDs:         query.UserIDs,
		Names:           query.Names,
		ExcludedUserIDs: query.ExcludedUserIDs,
	}
}

func (s *AccountUsecase) SearchMention(ctx context.Context, query string, page *commonmodel.PageReq, excludedUserIDs []int64) (*contractrepository.AccountPageResp, error) {
	query = strings.TrimSpace(query)
	status := enum.AccountStatusNormal
	return s.accountRepo.Page(ctx, &contractrepository.AccountGetReq{MentionQuery: &query, Status: &status, ExcludedUserIDs: excludedUserIDs}, page)
}

// Page 分页返回符合筛选条件的账号基础资料。
func (s *AccountUsecase) Page(ctx context.Context, query *model.AccountPageQuery, page *commonmodel.PageReq) (*contractrepository.AccountPageResp, error) {
	request := contractrepository.AccountGetReq{}
	if query != nil {
		request.UserID = query.ID
		request.IDAfter = query.IDAfter
		request.Name = query.Name
		request.Nickname = query.Nickname
		request.Email = query.Email
		request.EmailConfigured = query.EmailConfigured
		request.Phone = query.Phone
		request.Status = query.Status
	}
	return s.accountRepo.Page(ctx, &request, page)
}

func (s *AccountUsecase) UpdateProfile(ctx context.Context, profile *model.AccountProfileUpdate) (*model.Account, error) {
	return s.accountRepo.UpdateProfile(ctx, profile)
}

type UpdateAccountPasswordReq struct {
	UserID      int64
	OldPassword string
	NewPassword string
}

func (s *AccountUsecase) UpdatePassword(ctx context.Context, req *UpdateAccountPasswordReq) error {
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(req.UserID),
	})
	if err != nil {
		return err
	}
	if account.Status == nil || *account.Status != enum.AccountStatusNormal {
		switch {
		case account.Status != nil && *account.Status == enum.AccountStatusBanned:
			return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_BANNED)
		case account.Status != nil && *account.Status == enum.AccountStatusCancelled:
			return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_CANCELLED)
		default:
			return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
	}
	if !str.VerifyPassword(account.Password, req.OldPassword) {
		return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	passwordHash, err := str.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if err := s.authCacheRepo.DeleteUserSessions(ctx, req.UserID); err != nil {
		return err
	}
	return s.accountRepo.UpdatePassword(ctx, req.UserID, passwordHash)
}

type UpdateAccountEmailReq struct {
	UserID int64
	Email  string
	Code   string
}

func (s *AccountUsecase) UpdateEmail(ctx context.Context, req *UpdateAccountEmailReq) error {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(req.UserID),
	})
	if err != nil {
		return err
	}
	if account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	if account.Email == nil || *account.Email != email {
		exists, err := s.accountRepo.ExistsByAccount(ctx, email)
		if err != nil {
			return err
		}
		if exists {
			return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_ALREADY_EXISTS)
		}
	}
	if err := s.emailOtpUsecase.VerifyEmailOtp(ctx, &VerifyEmailOtpReq{
		UserID:  new(req.UserID),
		Email:   email,
		Code:    req.Code,
		Purpose: enum.VerificationPurposeUpdateEmail,
	}); err != nil {
		return err
	}
	return s.accountRepo.UpdateEmail(ctx, req.UserID, email)
}

type UpdateAccountPhoneReq struct {
	UserID int64
	Phone  string
	Code   string
}

func (s *AccountUsecase) UpdatePhone(ctx context.Context, req *UpdateAccountPhoneReq) error {
	phone := strings.TrimSpace(req.Phone)
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(req.UserID),
	})
	if err != nil {
		return err
	}
	if account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	if account.Phone == nil || *account.Phone != phone {
		exists, err := s.accountRepo.ExistsByAccount(ctx, phone)
		if err != nil {
			return err
		}
		if exists {
			return apperror.New(commonerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_ALREADY_EXISTS)
		}
	}
	if err := s.smsOtpUsecase.VerifyPhoneOtp(ctx, &VerifyPhoneOtpReq{
		UserID:  new(req.UserID),
		Phone:   phone,
		Code:    req.Code,
		Purpose: enum.VerificationPurposeUpdatePhone,
	}); err != nil {
		return err
	}
	return s.accountRepo.UpdatePhone(ctx, req.UserID, phone)
}

type UpdateAccountSettingReq struct {
	UserID      int64
	Account     *model.Account
	Preferences *model.Preferences
}

func (s *AccountUsecase) UpdateSetting(ctx context.Context, req *UpdateAccountSettingReq) (*model.Account, error) {
	var fullAccount *model.Account
	err := s.tx(ctx, func(ctx context.Context) error {
		req.Account.ID = req.UserID
		if _, err := s.accountRepo.Update(ctx, req.Account); err != nil {
			return err
		}

		req.Preferences.UserID = req.UserID
		if _, err := s.preferencesRepo.Upsert(ctx, req.Preferences); err != nil {
			return err
		}

		var err error
		fullAccount, err = s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
			UserID: new(req.UserID),
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return fullAccount, nil
}

func (s *AccountUsecase) Avatar(ctx context.Context, name string) ([]byte, error) {
	buf := &bytes.Buffer{}
	avatar := goavatar.Make(name, goavatar.WithSize(512))
	err := png.Encode(buf, avatar)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
