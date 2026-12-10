package usecase

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	commonModel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"common/pkg/util/str"
	commonevent "common/proto/gen/common/enums/event/v1"
	commonenums "common/proto/gen/common/enums/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"strings"
	"time"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"
	contractrpc "user/internal/biz/contract/rpc"

	"user/internal/biz/model"
	"user/internal/config"
	"user/internal/enum"

	"log/slog"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
)

type AuthUsecase struct {
	conf                     *config.Bootstrap
	logger                   *slog.Logger
	tx                       utilent.TxFunc
	accountRepo              contractrepository.AccountRepo
	prefsRepo                contractrepository.PreferencesRepo
	loginLogRepo             contractrepository.LoginLogRepo
	locationRepo             contractrepository.LocationRepo
	outboxRepo               contractrepository.OutboxEventRepo
	outboxUsecase            *OutboxUsecase
	authCacheRepo            contractcache.AuthCacheRepo
	emailOtpUsecase          *EmailOtpUsecase
	smsOtpUsecase            *SmsOtpUsecase
	totpRepo                 contractrepository.TotpRepo
	banRecordRepo            contractrepository.BanRecordRepo
	ipClient                 contractrpc.IPClient
	delayedTaskClient        contractrpc.DelayedTaskClient
	tokenUsecase             *TokenUsecase
	rbacAuthorizationUsecase *RbacAuthorizationUsecase
}

func NewAuthUsecase(
	conf *config.Bootstrap,
	logger *slog.Logger,
	tx utilent.TxFunc,
	accountRepo contractrepository.AccountRepo,
	prefsRepo contractrepository.PreferencesRepo,
	loginLogRepo contractrepository.LoginLogRepo,
	locationRepo contractrepository.LocationRepo,
	outboxRepo contractrepository.OutboxEventRepo,
	outboxUsecase *OutboxUsecase,
	authCacheRepo contractcache.AuthCacheRepo,
	emailOtpUsecase *EmailOtpUsecase,
	smsOtpUsecase *SmsOtpUsecase,
	totpRepo contractrepository.TotpRepo,
	banRecordRepo contractrepository.BanRecordRepo,
	ipClient contractrpc.IPClient,
	delayedTaskClient contractrpc.DelayedTaskClient,
	tokenUsecase *TokenUsecase,
	rbacAuthorizationUsecase *RbacAuthorizationUsecase,
) *AuthUsecase {
	return &AuthUsecase{
		conf:                     conf,
		logger:                   logger,
		tx:                       tx,
		accountRepo:              accountRepo,
		prefsRepo:                prefsRepo,
		loginLogRepo:             loginLogRepo,
		locationRepo:             locationRepo,
		outboxRepo:               outboxRepo,
		outboxUsecase:            outboxUsecase,
		authCacheRepo:            authCacheRepo,
		emailOtpUsecase:          emailOtpUsecase,
		smsOtpUsecase:            smsOtpUsecase,
		totpRepo:                 totpRepo,
		banRecordRepo:            banRecordRepo,
		ipClient:                 ipClient,
		delayedTaskClient:        delayedTaskClient,
		tokenUsecase:             tokenUsecase,
		rbacAuthorizationUsecase: rbacAuthorizationUsecase,
	}
}

type RegisterReq struct {
	Type     enum.RegisterType
	Name     string
	Password string
	Nickname *string
	Email    string
	Phone    string
	Code     string
	SkipOtp  bool
}

type CheckRegistrationAvailabilityReq struct {
	Name  *string
	Email *string
	Phone *string
}

type CheckRegistrationAvailabilityResp struct {
	NameAvailable    *bool
	EmailCanRegister *bool
	PhoneCanRegister *bool
}

type StartPasswordResetReq struct {
	Type  enum.VerificationType
	Email string
	Phone string
}

type CompletePasswordResetReq struct {
	Type     enum.VerificationType
	Email    string
	Phone    string
	Code     string
	Password string
	TotpCode string
}

func (s *AuthUsecase) StartPasswordReset(ctx context.Context, req *StartPasswordResetReq) error {
	account, err := s.passwordResetAccount(ctx, req.Type, req.Email, req.Phone)
	if err != nil {
		code, ok := apperror.BusinessCode(err)
		if ok && code == cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
			return nil
		}
		return err
	}
	if account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return nil
	}
	userID := account.ID
	switch req.Type {
	case enum.VerificationTypeEmail:
		_, err = s.emailOtpUsecase.SendEmailOtp(ctx, &SendEmailOtpReq{UserID: &userID, Email: req.Email, Purpose: enum.VerificationPurposePasswordReset})
	case enum.VerificationTypePhone:
		_, err = s.smsOtpUsecase.SendPhoneOtp(ctx, &SendPhoneOtpReq{UserID: &userID, Phone: req.Phone, Purpose: enum.VerificationPurposePasswordReset})
	default:
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if code, ok := apperror.BusinessCode(err); ok && code == cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_SEND_TOO_FREQUENT {
		return nil
	}
	return err
}

func (s *AuthUsecase) CompletePasswordReset(ctx context.Context, req *CompletePasswordResetReq) error {
	account, err := s.passwordResetAccount(ctx, req.Type, req.Email, req.Phone)
	if err != nil || account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID_OR_EXPIRED)
	}
	userID := account.ID
	switch req.Type {
	case enum.VerificationTypeEmail:
		err = s.emailOtpUsecase.VerifyEmailOtp(ctx, &VerifyEmailOtpReq{UserID: &userID, Email: req.Email, Code: req.Code, Purpose: enum.VerificationPurposePasswordReset})
	case enum.VerificationTypePhone:
		err = s.smsOtpUsecase.VerifyPhoneOtp(ctx, &VerifyPhoneOtpReq{UserID: &userID, Phone: req.Phone, Code: req.Code, Purpose: enum.VerificationPurposePasswordReset})
	default:
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err != nil {
		return err
	}
	totpRow, err := s.totpRepo.Get(ctx, &contractrepository.TotpGetReq{UserID: &userID})
	if err != nil {
		return err
	}
	if totpRow != nil && totpRow.Enable && (strings.TrimSpace(req.TotpCode) == "" || !totp.Validate(req.TotpCode, totpRow.Secret)) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_CODE_INVALID)
	}
	passwordHash, err := str.HashPassword(req.Password)
	if err != nil {
		return err
	}
	if err := s.authCacheRepo.DeleteUserSessions(ctx, account.ID); err != nil {
		return err
	}
	if err := s.accountRepo.UpdatePassword(ctx, account.ID, passwordHash); err != nil {
		return err
	}
	if account.Email != nil {
		_ = s.authCacheRepo.DeleteCode(ctx, &contractcache.VerificationCodeKeyReq{Type: enum.VerificationTypeEmail, Purpose: enum.VerificationPurposePasswordReset, Account: *account.Email, UserID: &userID})
	}
	if account.Phone != nil {
		_ = s.authCacheRepo.DeleteCode(ctx, &contractcache.VerificationCodeKeyReq{Type: enum.VerificationTypePhone, Purpose: enum.VerificationPurposePasswordReset, Account: *account.Phone, UserID: &userID})
	}
	return nil
}

func (s *AuthUsecase) passwordResetAccount(ctx context.Context, verificationType enum.VerificationType, email string, phone string) (*model.Account, error) {
	query := &contractrepository.AccountGetReq{}
	if verificationType == enum.VerificationTypeEmail {
		query.Emails = []string{email}
	} else {
		query.Phones = []string{phone}
	}
	account, err := s.accountRepo.Get(ctx, query)
	if err != nil {
		return nil, err
	}
	switch verificationType {
	case enum.VerificationTypeEmail:
		if account.Email == nil || *account.Email != email {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
		}
	case enum.VerificationTypePhone:
		if account.Phone == nil || *account.Phone != phone {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
		}
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return account, nil
}

func (s *AuthUsecase) CheckRegistrationAvailability(ctx context.Context, req *CheckRegistrationAvailabilityReq) (*CheckRegistrationAvailabilityResp, error) {
	resp := &CheckRegistrationAvailabilityResp{}
	if req.Name != nil {
		exists, err := s.accountRepo.ExistsByAccount(ctx, *req.Name)
		if err != nil {
			return nil, err
		}
		available := !exists
		resp.NameAvailable = &available
	}
	if req.Email != nil {
		exists, err := s.accountRepo.ExistsByAccount(ctx, *req.Email)
		if err != nil {
			return nil, err
		}
		canRegister := !exists
		resp.EmailCanRegister = &canRegister
	}
	if req.Phone != nil {
		exists, err := s.accountRepo.ExistsByAccount(ctx, *req.Phone)
		if err != nil {
			return nil, err
		}
		canRegister := !exists
		resp.PhoneCanRegister = &canRegister
	}
	return resp, nil
}

func (s *AuthUsecase) Register(ctx context.Context, req *RegisterReq) error {
	switch req.Type {
	case enum.RegisterTypeEmail:
		return s.registerEmail(ctx, req)
	case enum.RegisterTypePhone:
		return s.registerPhone(ctx, req)
	default:
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
}

// registerEmail 校验邮箱验证码后创建邮箱账号。
func (s *AuthUsecase) registerEmail(ctx context.Context, req *RegisterReq) error {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := s.validateRegistrationIdentifiers(ctx, email, req.Name); err != nil {
		return err
	}
	if !req.SkipOtp {
		if err := s.emailOtpUsecase.VerifyEmailOtp(ctx, &VerifyEmailOtpReq{Email: email, Code: req.Code, Purpose: enum.VerificationPurposeRegistration}); err != nil {
			return err
		}
	}
	passwordHash, err := str.HashPassword(req.Password)
	if err != nil {
		return err
	}
	return s.saveRegisteredAccount(ctx, &model.Account{Name: req.Name, Nickname: req.Nickname, Password: passwordHash, Email: new(email)})
}

// registerPhone 校验手机验证码后创建手机账号。
func (s *AuthUsecase) registerPhone(ctx context.Context, req *RegisterReq) error {
	phone := strings.TrimSpace(req.Phone)
	if err := s.validateRegistrationIdentifiers(ctx, phone, req.Name); err != nil {
		return err
	}
	if !req.SkipOtp {
		if err := s.smsOtpUsecase.VerifyPhoneOtp(ctx, &VerifyPhoneOtpReq{Phone: phone, Code: req.Code, Purpose: enum.VerificationPurposeRegistration}); err != nil {
			return err
		}
	}
	passwordHash, err := str.HashPassword(req.Password)
	if err != nil {
		return err
	}
	return s.saveRegisteredAccount(ctx, &model.Account{Name: req.Name, Nickname: req.Nickname, Password: passwordHash, Phone: new(phone)})
}

// validateRegistrationIdentifiers 校验联系方式和账号名均未被占用。
func (s *AuthUsecase) validateRegistrationIdentifiers(ctx context.Context, identifier, name string) error {
	if exists, err := s.accountRepo.ExistsByAccount(ctx, identifier); err != nil {
		return err
	} else if exists {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_ALREADY_EXISTS)
	}
	if exists, err := s.accountRepo.ExistsByAccount(ctx, name); err != nil {
		return err
	} else if exists {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NAME_TAKEN)
	}
	return nil
}

// saveRegisteredAccount 在同一事务内写入账号和注册事件，并尽力发布事件。
func (s *AuthUsecase) saveRegisteredAccount(ctx context.Context, account *model.Account) error {
	var outboxEvent *model.OutboxEvent
	err := s.tx(ctx, func(txCtx context.Context) error {
		created, err := s.accountRepo.Create(txCtx, account)
		if err != nil {
			return err
		}
		outboxEvent, err = s.outboxRepo.Save(txCtx, &contractrepository.OutboxEventSave{Event: &commonevent.Event{Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_REGISTER, Payload: &commonevent.Event_UserRegister{UserRegister: &commonevent.UserRegisterPayload{UserId: created.ID}}}})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err = s.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{ID: outboxEvent.ID}); err != nil {
			s.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type LoginReq struct {
	Type            enum.LoginType
	Realm           commonenum.LoginRealm
	Client          *model.LoginContext
	PasswordAccount string
	Password        string
	Code            string
	Email           string
	Phone           string
	SkipOtp         bool
}

type LoginResp struct {
	TokenPair model.TokenPair
	Account   *model.Account
}

func (s *AuthUsecase) Login(ctx context.Context, req *LoginReq) (*LoginResp, error) {
	client := s.prepareLoginClient(ctx, req.Client)
	audit := s.newLoginAudit(req, client)
	defer s.recordLoginAudit(ctx, audit)

	account, err := s.authenticateLogin(ctx, req, audit)
	if err != nil {
		return nil, err
	}

	allowed, err := s.rbacAuthorizationUsecase.CheckRealmAccess(ctx, account.ID, req.Realm)
	if err != nil {
		audit.FailureReason = new(enum.LoginFailureReasonInternal)
		return nil, err
	}
	if !allowed {
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}

	now := time.Now()
	sid := uuid.NewString()
	jti := uuid.NewString()
	sessionExpiresAt := now.Add(s.tokenUsecase.SessionTTL(ctx))
	prefs, err := s.prefsRepo.Get(ctx, &contractrepository.PreferencesGetReq{
		UserID: new(account.ID),
	})
	if err != nil {
		audit.FailureReason = new(enum.LoginFailureReasonInternal)
		return nil, err
	}
	language := commonenums.Language_LANGUAGE_UNSPECIFIED
	timezone := ""
	if prefs != nil {
		if prefs.Language != nil {
			language = enum.LanguageMap.MustToProto(*prefs.Language)
		}
		if prefs.Timezone != nil {
			timezone = *prefs.Timezone
		}
	}
	nickname := ""
	if account.Nickname != nil {
		nickname = *account.Nickname
	}
	accessToken, accessExpiresAt, err := s.tokenUsecase.GenerateAccess(ctx, &GenerateAccessTokenReq{
		UserID:    account.ID,
		SessionID: sid,
		Realm:     req.Realm,
		Name:      account.Name,
		Nickname:  nickname,
		Language:  language,
		Timezone:  timezone,
	})
	if err != nil {
		audit.FailureReason = new(enum.LoginFailureReasonInternal)
		return nil, err
	}
	refreshToken, refreshExpiresAt, err := s.tokenUsecase.GenerateRefresh(ctx, &GenerateRefreshTokenReq{
		UserID:    account.ID,
		SessionID: sid,
		Realm:     req.Realm,
		JTI:       jti,
	})
	if err != nil {
		audit.FailureReason = new(enum.LoginFailureReasonInternal)
		return nil, err
	}
	session := &model.RefreshSession{
		SessionID:        sid,
		UserID:           account.ID,
		Realm:            req.Realm,
		CurrentJTI:       jti,
		CreatedAt:        new(now),
		LastSeenAt:       new(now),
		SessionExpiresAt: new(sessionExpiresAt),
		Client:           *client,
	}
	sessionRedisTTL := sessionExpiresAt.Sub(now)
	if sessionRedisTTL <= 0 {
		sessionRedisTTL = time.Second
	}
	if refreshTokenTTL := s.tokenUsecase.RefreshTokenTTL(ctx); refreshTokenTTL < sessionRedisTTL {
		sessionRedisTTL = refreshTokenTTL
	}
	maxSessions := int(s.conf.GetBusiness().GetAuth().GetSession().GetMaxSessions())
	if maxSessions <= 0 {
		maxSessions = 5
	}
	if err := s.authCacheRepo.SaveSession(ctx, session, sessionRedisTTL, maxSessions); err != nil {
		audit.FailureReason = new(enum.LoginFailureReasonInternal)
		return nil, err
	}
	refreshTokenExpiresAt := refreshExpiresAt
	if refreshTokenExpiresAt == nil || sessionExpiresAt.Before(*refreshTokenExpiresAt) {
		refreshTokenExpiresAt = new(sessionExpiresAt)
	}
	tokenPair := &model.TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshTokenExpiresAt: refreshTokenExpiresAt,
		SessionExpiresAt:      new(sessionExpiresAt),
		SessionID:             sid,
	}
	audit.Status = enum.LoginStatusSuccess
	audit.SessionID = tokenPair.SessionID
	outboxEvent, err := s.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
		Event: &commonevent.Event{
			Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_LOGIN,
			Payload: &commonevent.Event_UserLogin{
				UserLogin: &commonevent.UserLoginPayload{
					UserId:     account.ID,
					Name:       account.Name,
					Account:    audit.AccountInput,
					Ip:         client.IP,
					UserAgent:  client.UserAgent,
					Realm:      req.Realm.String(),
					LoginType:  req.Type.String(),
					SessionId:  tokenPair.SessionID,
					AppName:    client.AppName,
					AppVersion: client.AppVersion,
					ClientType: client.ClientType.String(),
					DeviceType: client.DeviceType.String(),
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if outboxEvent != nil {
		if _, err := s.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			s.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return &LoginResp{
		TokenPair: *tokenPair,
		Account:   account,
	}, nil
}

func (s *AuthUsecase) authenticateLogin(ctx context.Context, req *LoginReq, audit *model.LoginLog) (*model.Account, error) {
	switch req.Type {
	case enum.LoginTypePassword:
		return s.authenticatePasswordLogin(ctx, req, audit)
	case enum.LoginTypeEmail:
		return s.authenticateEmailLogin(ctx, req, audit)
	case enum.LoginTypePhone:
		return s.authenticatePhoneLogin(ctx, req, audit)
	default:
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
}

func (s *AuthUsecase) prepareLoginClient(ctx context.Context, client *model.LoginContext) *model.LoginContext {
	if client == nil {
		client = &model.LoginContext{}
	}
	if client.ClientType == "" {
		client.ClientType = enum.ClientTypeUnknown
	}
	if client.DeviceType == "" {
		client.DeviceType = enum.DeviceTypeUnknown
	}
	if client.IP != "" && s.ipClient != nil {
		info, err := s.ipClient.Resolve(ctx, client.IP)
		if err != nil {
			s.logger.WarnContext(ctx, "resolve login ip failed", constant.LogFieldErr, err)
		} else if info != nil {
			client.Country = info.Country
			client.CountryCode = info.CountryCode
			client.Province = info.Province
			client.City = info.City
			client.ISP = info.ISP
		}
	}
	return client
}

func (*AuthUsecase) newLoginAudit(req *LoginReq, client *model.LoginContext) *model.LoginLog {
	audit := &model.LoginLog{LoginType: req.Type, Realm: req.Realm, Status: enum.LoginStatusFailed, ClientType: new(client.ClientType), DeviceType: new(client.DeviceType), OSName: client.OSName, OSVersion: client.OSVersion, BrowserName: client.BrowserName, BrowserVersion: client.BrowserVersion, AppName: client.AppName, AppVersion: client.AppVersion}
	if client.IP != "" {
		audit.IP = new(client.IP)
	}
	if client.Country != "" {
		audit.Country = new(client.Country)
	}
	if client.CountryCode != "" {
		audit.CountryCode = new(client.CountryCode)
	}
	if client.Province != "" {
		audit.Province = new(client.Province)
	}
	if client.City != "" {
		audit.City = new(client.City)
	}
	if client.ISP != "" {
		audit.ISP = new(client.ISP)
	}
	if client.UserAgent != "" {
		audit.UserAgent = new(client.UserAgent)
	}
	return audit
}

func (s *AuthUsecase) recordLoginAudit(ctx context.Context, audit *model.LoginLog) {
	if _, err := s.loginLogRepo.Create(ctx, audit); err != nil {
		s.logger.WarnContext(ctx, "record login log failed", constant.LogFieldErr, err)
		return
	}
	if audit.Status != enum.LoginStatusSuccess || audit.UserID == nil || (audit.Country == nil && audit.Province == nil && audit.City == nil) {
		return
	}
	if _, err := s.locationRepo.Upsert(ctx, &model.Location{UserID: *audit.UserID, Country: audit.Country, Province: audit.Province, City: audit.City}); err != nil {
		s.logger.WarnContext(ctx, "update login location failed", constant.LogFieldErr, err)
	}
}

func (s *AuthUsecase) authenticatePasswordLogin(ctx context.Context, req *LoginReq, audit *model.LoginLog) (*model.Account, error) {
	accountInput := strings.TrimSpace(req.PasswordAccount)
	audit.AccountInput = accountInput
	if accountInput == "" || strings.TrimSpace(req.Password) == "" {
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{Account: new(accountInput)})
	if err != nil || account == nil {
		if err != nil {
			code, ok := apperror.BusinessCode(err)
			if !ok || code != cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
				s.logger.WarnContext(ctx, "password login account lookup failed", constant.LogFieldErr, err)
			}
		}
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	if err := s.requireLoginableAccount(account, audit); err != nil {
		return nil, err
	}
	if !str.VerifyPassword(account.Password, req.Password) {
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	totpRow, err := s.totpRepo.Get(ctx, &contractrepository.TotpGetReq{UserID: new(account.ID)})
	if err != nil {
		return nil, err
	}
	if !req.SkipOtp && totpRow != nil && totpRow.Enable && (strings.TrimSpace(req.Code) == "" || !totp.Validate(req.Code, totpRow.Secret)) {
		audit.FailureReason = new(enum.LoginFailureReasonTotpInvalid)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_CODE_INVALID)
	}
	return account, nil
}

func (s *AuthUsecase) authenticateEmailLogin(ctx context.Context, req *LoginReq, audit *model.LoginLog) (*model.Account, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	audit.AccountInput = email
	if !req.SkipOtp {
		if err := s.emailOtpUsecase.VerifyEmailOtp(ctx, &VerifyEmailOtpReq{Email: email, Code: req.Code, Purpose: enum.VerificationPurposeLogin}); err != nil {
			audit.FailureReason = new(enum.LoginFailureReasonCodeInvalidOrExpired)
			return nil, err
		}
	}
	return s.authenticateVerifiedIdentifier(ctx, email, audit)
}

func (s *AuthUsecase) authenticatePhoneLogin(ctx context.Context, req *LoginReq, audit *model.LoginLog) (*model.Account, error) {
	phone := strings.TrimSpace(req.Phone)
	audit.AccountInput = phone
	if !req.SkipOtp {
		if err := s.smsOtpUsecase.VerifyPhoneOtp(ctx, &VerifyPhoneOtpReq{Phone: phone, Code: req.Code, Purpose: enum.VerificationPurposeLogin}); err != nil {
			audit.FailureReason = new(enum.LoginFailureReasonCodeInvalidOrExpired)
			return nil, err
		}
	}
	return s.authenticateVerifiedIdentifier(ctx, phone, audit)
}

func (s *AuthUsecase) authenticateVerifiedIdentifier(ctx context.Context, identifier string, audit *model.LoginLog) (*model.Account, error) {
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{Account: new(identifier)})
	if err != nil || account == nil {
		if err != nil {
			code, ok := apperror.BusinessCode(err)
			if !ok || code != cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
				return nil, err
			}
		}
		audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	if err := s.requireLoginableAccount(account, audit); err != nil {
		return nil, err
	}
	return account, nil
}

func (*AuthUsecase) requireLoginableAccount(account *model.Account, audit *model.LoginLog) error {
	audit.UserID = new(account.ID)
	if account.Status != nil && *account.Status == enum.AccountStatusNormal {
		return nil
	}
	audit.FailureReason = new(enum.LoginFailureReasonInvalidCredentials)
	if account.Status != nil && *account.Status == enum.AccountStatusBanned {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_BANNED)
	}
	if account.Status != nil && *account.Status == enum.AccountStatusCancelled {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_CANCELLED)
	}
	return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
}

func (s *AuthUsecase) RefreshToken(ctx context.Context, refreshToken string, realm commonenum.LoginRealm) (*model.TokenPair, error) {
	claims, session, account, now, err := s.loadRefreshContext(ctx, refreshToken, realm)
	if err != nil {
		return nil, err
	}
	allowed, err := s.rbacAuthorizationUsecase.CheckRealmAccess(ctx, account.ID, realm)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
	}
	newJTI, _, err := s.rotateRefreshSession(ctx, claims, session, realm, now)
	if err != nil {
		return nil, err
	}
	return s.issueRefreshedTokens(ctx, claims, session, account, realm, newJTI)
}

func (s *AuthUsecase) loadRefreshContext(ctx context.Context, refreshToken string, realm commonenum.LoginRealm) (*model.Token, *model.RefreshSession, *model.Account, time.Time, error) {
	claims, err := s.tokenUsecase.Parse(ctx, refreshToken)
	if err != nil || claims.Type != enum.TokenTypeRefresh || claims.Realm != realm || claims.SessionID == "" || claims.JTI == "" {
		return nil, nil, nil, time.Time{}, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	session, err := s.authCacheRepo.GetSession(ctx, realm, claims.SessionID)
	if err != nil {
		return nil, nil, nil, time.Time{}, err
	}
	now := time.Now()
	if session == nil || session.UserID != claims.UserID || session.Realm != realm || session.SessionExpiresAt == nil || !session.SessionExpiresAt.After(now) {
		return nil, nil, nil, time.Time{}, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(claims.UserID),
	})
	if err != nil {
		code, ok := apperror.BusinessCode(err)
		if ok && code == cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
			return nil, nil, nil, time.Time{}, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
		}
		return nil, nil, nil, time.Time{}, err
	}
	if account == nil || account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return nil, nil, nil, time.Time{}, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	return &claims, session, account, now, nil
}

func (s *AuthUsecase) rotateRefreshSession(ctx context.Context, claims *model.Token, session *model.RefreshSession, realm commonenum.LoginRealm, now time.Time) (string, time.Duration, error) {
	if session.CurrentJTI != claims.JTI {
		if err := s.authCacheRepo.DeleteSession(ctx, realm, claims.UserID, claims.SessionID); err != nil {
			s.logger.WarnContext(ctx, "refresh session cleanup failed", "user_id", claims.UserID, "error", err)
		}
		return "", 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	newJTI := uuid.NewString()
	sessionRedisTTL := session.SessionExpiresAt.Sub(now)
	if sessionRedisTTL <= 0 {
		sessionRedisTTL = time.Second
	}
	if refreshTokenTTL := s.tokenUsecase.RefreshTokenTTL(ctx); refreshTokenTTL < sessionRedisTTL {
		sessionRedisTTL = refreshTokenTTL
	}
	rotated, err := s.authCacheRepo.RotateSessionJTI(ctx, realm, claims.SessionID, claims.JTI, newJTI, new(now), sessionRedisTTL)
	if err != nil {
		return "", 0, err
	}
	if !rotated {
		if err := s.authCacheRepo.DeleteSession(ctx, realm, claims.UserID, claims.SessionID); err != nil {
			s.logger.WarnContext(ctx, "refresh session cleanup failed", "user_id", claims.UserID, "error", err)
		}
		return "", 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	session.CurrentJTI = newJTI
	session.LastSeenAt = new(now)
	if err := s.authCacheRepo.TouchSession(ctx, session, sessionRedisTTL); err != nil {
		return "", 0, err
	}
	return newJTI, sessionRedisTTL, nil
}

func (s *AuthUsecase) issueRefreshedTokens(ctx context.Context, claims *model.Token, session *model.RefreshSession, account *model.Account, realm commonenum.LoginRealm, newJTI string) (*model.TokenPair, error) {
	nickname := ""
	if account.Nickname != nil {
		nickname = *account.Nickname
	}
	language := commonenums.Language_LANGUAGE_UNSPECIFIED
	timezone := ""
	prefs, err := s.prefsRepo.Get(ctx, &contractrepository.PreferencesGetReq{
		UserID: new(claims.UserID),
	})
	if err != nil {
		return nil, err
	}
	if prefs != nil {
		if prefs.Language != nil {
			language = enum.LanguageMap.MustToProto(*prefs.Language)
		}
		if prefs.Timezone != nil {
			timezone = *prefs.Timezone
		}
	}
	accessToken, accessExpiresAt, err := s.tokenUsecase.GenerateAccess(ctx, &GenerateAccessTokenReq{
		UserID:    claims.UserID,
		SessionID: claims.SessionID,
		Realm:     realm,
		Name:      account.Name,
		Nickname:  nickname,
		Language:  language,
		Timezone:  timezone,
	})
	if err != nil {
		return nil, err
	}
	newRefreshToken, refreshExpiresAt, err := s.tokenUsecase.GenerateRefresh(ctx, &GenerateRefreshTokenReq{
		UserID:    claims.UserID,
		SessionID: claims.SessionID,
		Realm:     realm,
		JTI:       newJTI,
	})
	if err != nil {
		return nil, err
	}
	sessionExpiresAt := session.SessionExpiresAt
	refreshTokenExpiresAt := refreshExpiresAt
	if refreshTokenExpiresAt == nil || sessionExpiresAt.Before(*refreshTokenExpiresAt) {
		refreshTokenExpiresAt = sessionExpiresAt
	}
	return &model.TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          newRefreshToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshTokenExpiresAt: refreshTokenExpiresAt,
		SessionExpiresAt:      sessionExpiresAt,
		SessionID:             claims.SessionID,
	}, nil
}

func (s *AuthUsecase) Logout(ctx context.Context, accessToken string, realm commonenum.LoginRealm) error {
	claims, err := s.tokenUsecase.Parse(ctx, accessToken)
	if err != nil || claims.Type != enum.TokenTypeAccess || claims.Realm != realm || claims.SessionID == "" {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	if err := s.authCacheRepo.DeleteSession(ctx, realm, claims.UserID, claims.SessionID); err != nil {
		return err
	}
	outboxEvent, err := s.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
		Event: &commonevent.Event{
			Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_LOGOUT,
			Payload: &commonevent.Event_UserLogout{
				UserLogout: &commonevent.UserLogoutPayload{
					UserId:    claims.UserID,
					Name:      claims.Name,
					SessionId: claims.SessionID,
					Realm:     realm.String(),
				},
			},
		},
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := s.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			s.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type ParseTokenResp struct {
	User      *commonModel.User
	SessionID string
	Realm     commonenum.LoginRealm
}

func (s *AuthUsecase) ParseToken(ctx context.Context, accessToken string, realm commonenum.LoginRealm) (*ParseTokenResp, error) {
	if accessToken == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	claims, err := s.tokenUsecase.Parse(ctx, accessToken)
	if err != nil || claims.Type != enum.TokenTypeAccess || claims.Realm != realm || claims.SessionID == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	session, err := s.authCacheRepo.GetSession(ctx, realm, claims.SessionID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if session == nil || session.UserID != claims.UserID || session.Realm != realm || session.SessionExpiresAt == nil || !session.SessionExpiresAt.After(now) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	account, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: new(claims.UserID)})
	if err != nil || account == nil || account.Status == nil || *account.Status != enum.AccountStatusNormal {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_INVALID)
	}
	session.LastSeenAt = new(now)
	sessionRedisTTL := session.SessionExpiresAt.Sub(now)
	if sessionRedisTTL <= 0 {
		sessionRedisTTL = time.Second
	}
	if refreshTokenTTL := s.tokenUsecase.RefreshTokenTTL(ctx); refreshTokenTTL < sessionRedisTTL {
		sessionRedisTTL = refreshTokenTTL
	}
	if err := s.authCacheRepo.TouchSession(ctx, session, sessionRedisTTL); err != nil {
		return nil, err
	}
	return &ParseTokenResp{
		User: &commonModel.User{
			ID:       claims.UserID,
			Name:     claims.Name,
			Nickname: claims.Nickname,
			Language: claims.Language,
			Timezone: claims.Timezone,
		},
		SessionID: claims.SessionID,
		Realm:     realm,
	}, nil
}

type CancelAccountReq struct {
	UserID   int64
	Password string
	Code     string
}

func (s *AuthUsecase) CancelAccount(ctx context.Context, req *CancelAccountReq) error {
	user, err := s.accountRepo.Get(ctx, &contractrepository.AccountGetReq{
		UserID: new(req.UserID),
	})
	if err != nil {
		return err
	}
	if user == nil || user.Status == nil || *user.Status != enum.AccountStatusNormal || !str.VerifyPassword(user.Password, req.Password) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_INVALID_CREDENTIALS)
	}
	totpRow, err := s.totpRepo.Get(ctx, &contractrepository.TotpGetReq{
		UserID: new(req.UserID),
	})
	if err != nil {
		return err
	}
	if totpRow != nil && totpRow.Enable && (strings.TrimSpace(req.Code) == "" || !totp.Validate(req.Code, totpRow.Secret)) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOTP_CODE_INVALID)
	}
	var outboxEvent *model.OutboxEvent
	err = s.tx(ctx, func(ctx context.Context) error {
		if _, err := s.accountRepo.UpdateStatus(ctx, req.UserID, enum.AccountStatusCancelled); err != nil {
			return err
		}
		if err := s.authCacheRepo.DeleteUserSessions(ctx, req.UserID); err != nil {
			return err
		}
		if err := s.authCacheRepo.DeleteUserAuthorizations(ctx, req.UserID); err != nil {
			s.logger.WarnContext(ctx, "authorization cache invalidation failed", "user_id", req.UserID, "error", err)
		}
		outboxEvent, err = s.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_ACCOUNT_CANCELLED,
				Payload: &commonevent.Event_UserAccountCancelled{
					UserAccountCancelled: &commonevent.UserAccountCancelledPayload{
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
		if _, err := s.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			s.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type BanAccountReq struct {
	UserID        int64
	OperatorID    int64
	OperatorRealm commonenum.LoginRealm
	Reason        string
	Remark        string
	BannedUntil   *time.Time
}

type BanAccountResp struct {
	BanRecordID int64
}

func (s *AuthUsecase) BanAccount(ctx context.Context, req *BanAccountReq) (*BanAccountResp, error) {
	var record *model.BanRecord
	var outboxEvent *model.OutboxEvent
	err := s.tx(ctx, func(ctx context.Context) error {
		var err error
		record, err = s.banRecordRepo.Create(ctx, &model.BanRecord{
			UserID:        req.UserID,
			OperatorID:    req.OperatorID,
			OperatorRealm: req.OperatorRealm,
			Reason:        strings.TrimSpace(req.Reason),
			Remark:        req.Remark,
			StartedAt:     new(time.Now()),
			BannedUntil:   req.BannedUntil,
		})
		if err != nil {
			return err
		}
		if _, err := s.accountRepo.UpdateStatus(ctx, req.UserID, enum.AccountStatusBanned); err != nil {
			return err
		}
		if err := s.authCacheRepo.DeleteUserSessions(ctx, req.UserID); err != nil {
			return err
		}
		if err := s.authCacheRepo.DeleteUserAuthorizations(ctx, req.UserID); err != nil {
			s.logger.WarnContext(ctx, "authorization cache invalidation failed", "user_id", req.UserID, "error", err)
		}
		payload := &commonevent.UserAccountBannedPayload{
			UserId:        req.UserID,
			OperatorId:    req.OperatorID,
			OperatorRealm: req.OperatorRealm.String(),
			BanRecordId:   record.ID,
			Reason:        strings.TrimSpace(req.Reason),
		}
		if req.BannedUntil != nil {
			payload.BannedUntilUnixSeconds = req.BannedUntil.Unix()
		}
		outboxEvent, err = s.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_ACCOUNT_BANNED,
				Payload: &commonevent.Event_UserAccountBanned{
					UserAccountBanned: payload,
				},
			},
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	if outboxEvent != nil {
		if _, err := s.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			s.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	if req.BannedUntil != nil {
		if err := s.delayedTaskClient.RegisterUnbanAccounts(ctx, req.UserID, req.BannedUntil); err != nil {
			return nil, err
		}
	}
	return &BanAccountResp{
		BanRecordID: record.ID,
	}, nil
}

func (s *AuthUsecase) UnbanAccounts(ctx context.Context, userIDs []int64) error {
	return s.accountRepo.UnbanBanned(ctx, lo.Uniq(userIDs))
}
