package service

import (
	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	cerrors "common/proto/gen/common/errors/v1"
	v1 "common/proto/gen/user/v1"
	"context"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"user/internal/biz/model"
	"user/internal/biz/usecase"
	"user/internal/config"
	"user/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthService struct {
	v1.UnimplementedAuthServiceServer
	conf        *config.Bootstrap
	authUsecase *usecase.AuthUsecase
	phoneRe     *regexp.Regexp
	nameRe      *regexp.Regexp
	codeRe      *regexp.Regexp
}

func NewAuthService(
	conf *config.Bootstrap,
	authUsecase *usecase.AuthUsecase,
) *AuthService {
	return &AuthService{
		conf:        conf,
		authUsecase: authUsecase,
		phoneRe:     regexp.MustCompile(`^1[3-9]\d{9}$`),
		nameRe:      regexp.MustCompile("^[a-z0-9]+(?:[-_][a-z0-9]+)*$"),
		codeRe:      regexp.MustCompile("^[A-Za-z0-9]{6}$"),
	}
}

func (s *AuthService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterAuthServiceServer(gs, s)
}

func (s *AuthService) RegisterHTTP(hs *http.Server) {
}

func (s *AuthService) CheckRegistrationAvailability(ctx context.Context, req *v1.CheckRegistrationAvailability_Req) (*v1.CheckRegistrationAvailability_Resp, error) {
	if req == nil || (req.Name == nil && req.Email == nil && req.Phone == nil) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	availabilityReq := &usecase.CheckRegistrationAvailabilityReq{}
	if req.Name != nil {
		name := strings.ToLower(strings.TrimSpace(req.GetName()))
		length := utf8.RuneCountInString(name)
		if length < 4 || length > 32 || !s.nameRe.MatchString(name) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NAME_INVALID)
		}
		availabilityReq.Name = new(name)
	}
	if req.Email != nil {
		email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
		if !s.validateEmail(email) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
		}
		availabilityReq.Email = new(email)
	}
	if req.Phone != nil {
		phone := strings.TrimSpace(req.GetPhone())
		if !s.phoneRe.MatchString(phone) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
		}
		availabilityReq.Phone = new(phone)
	}
	resp, err := s.authUsecase.CheckRegistrationAvailability(ctx, availabilityReq)
	if err != nil {
		return nil, err
	}
	return &v1.CheckRegistrationAvailability_Resp{
		NameAvailable:    resp.NameAvailable,
		EmailCanRegister: resp.EmailCanRegister,
		PhoneCanRegister: resp.PhoneCanRegister,
	}, nil
}

func (s *AuthService) StartPasswordReset(ctx context.Context, req *v1.StartPasswordReset_Req) (*v1.StartPasswordReset_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	resetReq := &usecase.StartPasswordResetReq{}
	switch identifier := req.GetIdentifier().(type) {
	case *v1.StartPasswordReset_Req_Email:
		email := strings.ToLower(strings.TrimSpace(identifier.Email))
		if !s.validateEmail(email) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
		}
		resetReq.Type, resetReq.Email = enum.VerificationTypeEmail, email
	case *v1.StartPasswordReset_Req_Phone:
		phone := strings.TrimSpace(identifier.Phone)
		if !s.phoneRe.MatchString(phone) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
		}
		resetReq.Type, resetReq.Phone = enum.VerificationTypePhone, phone
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.authUsecase.StartPasswordReset(ctx, resetReq); err != nil {
		return nil, err
	}
	return &v1.StartPasswordReset_Resp{}, nil
}

func (s *AuthService) CompletePasswordReset(ctx context.Context, req *v1.CompletePasswordReset_Req) (*v1.CompletePasswordReset_Resp, error) {
	if req == nil || !s.codeRe.MatchString(strings.TrimSpace(req.GetCode())) || !s.validatePassword(req.GetNewPassword()) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	resetReq := &usecase.CompletePasswordResetReq{Code: strings.TrimSpace(req.GetCode()), Password: req.GetNewPassword(), TotpCode: strings.TrimSpace(req.GetTotpCode())}
	switch identifier := req.GetIdentifier().(type) {
	case *v1.CompletePasswordReset_Req_Email:
		email := strings.ToLower(strings.TrimSpace(identifier.Email))
		if !s.validateEmail(email) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
		}
		resetReq.Type, resetReq.Email = enum.VerificationTypeEmail, email
	case *v1.CompletePasswordReset_Req_Phone:
		phone := strings.TrimSpace(identifier.Phone)
		if !s.phoneRe.MatchString(phone) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
		}
		resetReq.Type, resetReq.Phone = enum.VerificationTypePhone, phone
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.authUsecase.CompletePasswordReset(ctx, resetReq); err != nil {
		return nil, err
	}
	return &v1.CompletePasswordReset_Resp{}, nil
}

func (s *AuthService) Register(ctx context.Context, req *v1.Register_Req) (*v1.Register_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	registerType, ok := enum.RegisterTypeMap.ToEnum(req.GetType())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	name := strings.ToLower(strings.TrimSpace(req.GetName()))
	nameLength := utf8.RuneCountInString(name)
	if nameLength < 4 || nameLength > 32 || !s.nameRe.MatchString(name) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NAME_INVALID)
	}
	password := req.GetPassword()
	if !s.validatePassword(password) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	var nickname *string
	if req.Nickname != nil {
		value := strings.TrimSpace(req.GetNickname())
		length := utf8.RuneCountInString(value)
		if !utf8.ValidString(value) || length < 2 || length > 32 {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_NICKNAME_INVALID)
		}
		for _, r := range value {
			if unicode.IsControl(r) {
				return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_NICKNAME_INVALID)
			}
		}
		nickname = new(value)
	}
	ucReq := &usecase.RegisterReq{
		Type:     registerType,
		Name:     name,
		Password: password,
		Nickname: nickname,
		SkipOtp:  req.GetSkipOtp(),
	}
	switch registerType {
	case enum.RegisterTypeEmail:
		cred := req.GetEmailCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		email := strings.ToLower(strings.TrimSpace(cred.GetEmail()))
		if !s.validateEmail(email) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
		}
		code := strings.TrimSpace(cred.GetCode())
		if !req.GetSkipOtp() && !s.codeRe.MatchString(code) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID)
		}
		ucReq.Email = email
		ucReq.Code = code
	case enum.RegisterTypePhone:
		cred := req.GetPhoneCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		phone := strings.TrimSpace(cred.GetPhone())
		code := strings.TrimSpace(cred.GetCode())
		if !s.phoneRe.MatchString(phone) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
		}
		if !req.GetSkipOtp() && !s.codeRe.MatchString(code) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID)
		}
		ucReq.Phone = phone
		ucReq.Code = code
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	err := s.authUsecase.Register(ctx, ucReq)
	return &v1.Register_Resp{}, err
}
func (s *AuthService) Login(ctx context.Context, req *v1.Login_Req) (*v1.Login_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	loginType, ok := enum.LoginTypeMap.ToEnum(req.GetType())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	client := req.GetClient()
	clientContext := &model.LoginContext{
		ClientType: enum.ClientTypeUnknown,
		DeviceType: enum.DeviceTypeUnknown,
	}
	if client != nil {
		clientType, ok := enum.ClientTypeMap.ToEnum(client.GetClientType())
		if !ok {
			clientType = enum.ClientTypeUnknown
		}
		deviceType, ok := enum.DeviceTypeMap.ToEnum(client.GetDeviceType())
		if !ok {
			deviceType = enum.DeviceTypeUnknown
		}
		clientContext = &model.LoginContext{
			IP:             client.GetIp(),
			UserAgent:      client.GetUserAgent(),
			ClientType:     clientType,
			DeviceType:     deviceType,
			OSName:         client.GetOsName(),
			OSVersion:      client.GetOsVersion(),
			BrowserName:    client.GetBrowserName(),
			BrowserVersion: client.GetBrowserVersion(),
			AppName:        client.GetAppName(),
			AppVersion:     client.GetAppVersion(),
		}
	}
	ucReq := &usecase.LoginReq{
		Type:    loginType,
		Realm:   realm,
		Client:  clientContext,
		SkipOtp: req.GetSkipOtp(),
	}
	switch loginType {
	case enum.LoginTypePassword:
		cred := req.GetPasswordCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		account := strings.ToLower(strings.TrimSpace(cred.GetAccount()))
		ucReq.PasswordAccount = account
		ucReq.Password = cred.GetPassword()
		ucReq.Code = cred.GetCode()
	case enum.LoginTypeEmail:
		cred := req.GetEmailCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		email := strings.ToLower(strings.TrimSpace(cred.GetEmail()))
		code := strings.TrimSpace(cred.GetCode())
		ucReq.Email = email
		ucReq.Code = code
	case enum.LoginTypePhone:
		cred := req.GetPhoneCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		phone := strings.TrimSpace(cred.GetPhone())
		code := strings.TrimSpace(cred.GetCode())
		ucReq.Phone = phone
		ucReq.Code = code
	}
	res, err := s.authUsecase.Login(ctx, ucReq)
	if err != nil {
		return nil, err
	}
	var account *v1.Login_Resp_Account
	if res.Account != nil {
		basic := &v1.Login_Resp_AccountBasic{
			Id:            res.Account.ID,
			Name:          res.Account.Name,
			Nickname:      res.Account.Nickname,
			Url:           res.Account.URL,
			AvatarAssetId: res.Account.AvatarAssetID,
			Introduction:  res.Account.Introduction,
			FollowCount:   res.Account.FollowCount,
			FollowerCount: res.Account.FollowerCount,
		}
		if res.Account.Mbti != nil {
			basic.Mbti = res.Account.Mbti
		}
		if res.Account.Status != nil {
			basic.Status = enum.AccountStatusMap.MustToProto(*res.Account.Status)
		}
		if res.Account.CreatedAt != nil {
			basic.CreatedAt = timestamppb.New(*res.Account.CreatedAt)
		}
		if res.Account.UpdatedAt != nil {
			basic.UpdatedAt = timestamppb.New(*res.Account.UpdatedAt)
		}
		account = &v1.Login_Resp_Account{
			Basic: basic,
			Contact: &v1.Login_Resp_AccountContact{
				UserId: res.Account.ID,
				Email:  res.Account.Email,
				Phone:  res.Account.Phone,
			},
		}
	}
	reply := &v1.Login_Resp{
		AccessToken:  res.TokenPair.AccessToken,
		RefreshToken: res.TokenPair.RefreshToken,
		Account:      account,
	}
	if res.TokenPair.AccessTokenExpiresAt != nil {
		reply.AccessTokenExpiresAt = timestamppb.New(*res.TokenPair.AccessTokenExpiresAt)
	}
	if res.TokenPair.RefreshTokenExpiresAt != nil {
		reply.RefreshTokenExpiresAt = timestamppb.New(*res.TokenPair.RefreshTokenExpiresAt)
	}
	if res.TokenPair.SessionExpiresAt != nil {
		reply.SessionExpiresAt = timestamppb.New(*res.TokenPair.SessionExpiresAt)
	}
	return reply, nil
}

func (s *AuthService) validatePassword(password string) bool {
	if len(password) < 6 || len(password) > 64 {
		return false
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if r < '!' || r > '~' {
			return false
		}
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

func (s *AuthService) validateEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && strings.Contains(email, "@") && utf8.RuneCountInString(email) <= 254
}

func (s *AuthService) RefreshToken(ctx context.Context, req *v1.RefreshToken_Req) (*v1.RefreshToken_Resp, error) {
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	res, err := s.authUsecase.RefreshToken(ctx, req.GetRefreshToken(), realm)
	if err != nil {
		return nil, err
	}
	reply := &v1.RefreshToken_Resp{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
	}
	if res.AccessTokenExpiresAt != nil {
		reply.AccessTokenExpiresAt = timestamppb.New(*res.AccessTokenExpiresAt)
	}
	if res.RefreshTokenExpiresAt != nil {
		reply.RefreshTokenExpiresAt = timestamppb.New(*res.RefreshTokenExpiresAt)
	}
	if res.SessionExpiresAt != nil {
		reply.SessionExpiresAt = timestamppb.New(*res.SessionExpiresAt)
	}
	return reply, nil
}

func (s *AuthService) Logout(ctx context.Context, req *v1.Logout_Req) (*v1.Logout_Resp, error) {
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	err := s.authUsecase.Logout(ctx, req.GetAccessToken(), realm)
	return &v1.Logout_Resp{}, err
}

func (s *AuthService) ParseToken(ctx context.Context, req *v1.ParseToken_Req) (*v1.ParseToken_Resp, error) {
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	res, err := s.authUsecase.ParseToken(ctx, req.GetAccessToken(), realm)
	if err != nil {
		return nil, err
	}
	user := res.User
	return &v1.ParseToken_Resp{
		User: &v1.ParseToken_Resp_TokenUser{
			Id:        user.ID,
			Name:      user.Name,
			Nickname:  user.Nickname,
			Language:  user.Language,
			Timezone:  user.Timezone,
			SessionId: res.SessionID,
			Realm:     commonenum.LoginRealmMap.MustToProto(res.Realm),
		},
	}, nil
}

func (s *AuthService) CancelAccount(ctx context.Context, req *v1.CancelAccount_Req) (*v1.CancelAccount_Resp, error) {
	if req == nil || req.GetUserId() == 0 || strings.TrimSpace(req.GetPassword()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	err := s.authUsecase.CancelAccount(ctx, &usecase.CancelAccountReq{
		UserID:   req.GetUserId(),
		Password: req.GetPassword(),
		Code:     req.GetCode(),
	})
	return &v1.CancelAccount_Resp{}, err
}

func (s *AuthService) BanAccount(ctx context.Context, req *v1.BanAccount_Req) (*v1.BanAccount_Resp, error) {
	if req == nil || req.GetUserId() == 0 || req.GetOperatorId() == 0 || strings.TrimSpace(req.GetReason()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetOperatorRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var bannedUntil *time.Time
	if req.GetBannedUntil() != nil {
		bannedUntil = new(req.GetBannedUntil().AsTime())
	}
	res, err := s.authUsecase.BanAccount(ctx, &usecase.BanAccountReq{
		UserID:        req.GetUserId(),
		OperatorID:    req.GetOperatorId(),
		OperatorRealm: realm,
		Reason:        req.GetReason(),
		Remark:        req.GetRemark(),
		BannedUntil:   bannedUntil,
	})
	if err != nil {
		return nil, err
	}
	return &v1.BanAccount_Resp{
		BanRecordId: res.BanRecordID,
	}, nil
}

func (s *AuthService) UnbanAccounts(ctx context.Context, req *v1.UnbanAccounts_Req) (*v1.UnbanAccounts_Resp, error) {
	if req == nil || len(req.GetUserIds()) == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.authUsecase.UnbanAccounts(ctx, req.GetUserIds()); err != nil {
		return nil, err
	}
	return &v1.UnbanAccounts_Resp{}, nil
}
