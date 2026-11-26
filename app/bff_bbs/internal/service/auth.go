package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	bbsuserv1enum "common/proto/gen/bff_bbs/user/enum/v1"
	bbsuserv1 "common/proto/gen/bff_bbs/user/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/biz/usecase"
	"bff_bbs/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthService struct {
	bbsuserv1.UnimplementedAuthServiceServer
	authUsecase *usecase.AuthUsecase
	phoneRe     *regexp.Regexp
	nameRe      *regexp.Regexp
	codeRe      *regexp.Regexp
}

func NewAuthService(
	authUsecase *usecase.AuthUsecase,
) *AuthService {
	return &AuthService{
		authUsecase: authUsecase,
		phoneRe:     regexp.MustCompile(`^1[3-9]\d{9}$`),
		nameRe:      regexp.MustCompile(`^[a-z0-9]+(?:[-_][a-z0-9]+)*$`),
		codeRe:      regexp.MustCompile(`^[A-Za-z0-9]{6}$`),
	}
}

func (s *AuthService) RegisterGrpc(gs *grpc.Server) {
}

func (s *AuthService) RegisterHTTP(hs *http.Server) {
	bbsuserv1.RegisterAuthServiceHTTPServer(hs, s)
}

func (s *AuthService) CheckRegistrationAvailability(ctx context.Context, req *bbsuserv1.CheckRegistrationAvailability_Req) (*bbsuserv1.CheckRegistrationAvailability_Resp, error) {
	if req == nil || (req.Name == nil && req.Email == nil && req.Phone == nil) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	availabilityReq := &model.CheckRegistrationAvailabilityReq{}
	if req.Name != nil {
		name, err := s.normalizeName(req.GetName())
		if err != nil {
			return nil, err
		}
		availabilityReq.Name = new(name)
	}
	if req.Email != nil {
		email, err := s.normalizeEmail(req.GetEmail())
		if err != nil {
			return nil, err
		}
		availabilityReq.Email = new(email)
	}
	if req.Phone != nil {
		phone, err := s.normalizePhone(req.GetPhone())
		if err != nil {
			return nil, err
		}
		availabilityReq.Phone = new(phone)
	}
	availability, err := s.authUsecase.CheckRegistrationAvailability(ctx, availabilityReq)
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.CheckRegistrationAvailability_Resp{
		NameAvailable:    availability.NameAvailable,
		EmailCanRegister: availability.EmailCanRegister,
		PhoneCanRegister: availability.PhoneCanRegister,
	}, nil
}

func (s *AuthService) StartPasswordReset(ctx context.Context, req *bbsuserv1.StartPasswordReset_Req) (*bbsuserv1.StartPasswordReset_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	resetReq := &model.PasswordResetIdentifierReq{}
	switch identifier := req.Identifier.(type) {
	case *bbsuserv1.StartPasswordReset_Req_Email:
		email, err := s.normalizeEmail(identifier.Email)
		if err != nil {
			return nil, err
		}
		resetReq.Email = email
	case *bbsuserv1.StartPasswordReset_Req_Phone:
		phone, err := s.normalizePhone(identifier.Phone)
		if err != nil {
			return nil, err
		}
		resetReq.Phone = phone
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.authUsecase.StartPasswordReset(ctx, resetReq); err != nil {
		// Older user-service instances can still surface an account-not-found error.
		// Keep the public reset endpoint opaque while those instances are rolling forward.
		if code, ok := apperror.BusinessCode(err); ok && code == cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND {
			return &bbsuserv1.StartPasswordReset_Resp{}, nil
		}
		return nil, err
	}
	return &bbsuserv1.StartPasswordReset_Resp{}, nil
}

func (s *AuthService) CompletePasswordReset(ctx context.Context, req *bbsuserv1.CompletePasswordReset_Req) (*bbsuserv1.CompletePasswordReset_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	code, err := s.normalizeCode(req.GetCode())
	if err != nil {
		return nil, err
	}
	if err := s.validatePassword(req.GetNewPassword()); err != nil {
		return nil, err
	}
	resetReq := &model.CompletePasswordResetReq{Code: code, Password: req.GetNewPassword(), TotpCode: strings.TrimSpace(req.GetTotpCode())}
	switch identifier := req.Identifier.(type) {
	case *bbsuserv1.CompletePasswordReset_Req_Email:
		email, err := s.normalizeEmail(identifier.Email)
		if err != nil {
			return nil, err
		}
		resetReq.Email = email
	case *bbsuserv1.CompletePasswordReset_Req_Phone:
		phone, err := s.normalizePhone(identifier.Phone)
		if err != nil {
			return nil, err
		}
		resetReq.Phone = phone
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.authUsecase.CompletePasswordReset(ctx, resetReq); err != nil {
		return nil, err
	}
	return &bbsuserv1.CompletePasswordReset_Resp{}, nil
}

func (s *AuthService) Register(ctx context.Context, req *bbsuserv1.Register_Req) (*bbsuserv1.Register_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REGISTER_CREDENTIAL_REQUIRED)
	}
	registerType, ok := enum.RegisterTypeMap.ToEnum(req.GetType())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REGISTER_TYPE_INVALID)
	}
	name, err := s.normalizeName(req.GetName())
	if err != nil {
		return nil, err
	}
	nickname, err := s.normalizeNickname(req.Nickname)
	if err != nil {
		return nil, err
	}
	if err := s.validatePassword(req.GetPassword()); err != nil {
		return nil, err
	}
	ucReq := &usecase.RegisterReq{
		Type:     registerType,
		Name:     name,
		Password: req.GetPassword(),
		Nickname: nickname,
	}
	switch registerType {
	case enum.RegisterTypeEmail:
		cred := req.GetEmailCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REGISTER_CREDENTIAL_REQUIRED)
		}
		email, err := s.normalizeEmail(cred.GetEmail())
		if err != nil {
			return nil, err
		}
		code, err := s.normalizeCode(cred.GetCode())
		if err != nil {
			return nil, err
		}
		ucReq.Email = email
		ucReq.Code = code
	case enum.RegisterTypePhone:
		cred := req.GetPhoneCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REGISTER_CREDENTIAL_REQUIRED)
		}
		phone, err := s.normalizePhone(cred.GetPhone())
		if err != nil {
			return nil, err
		}
		code, err := s.normalizeCode(cred.GetCode())
		if err != nil {
			return nil, err
		}
		ucReq.Phone = phone
		ucReq.Code = code
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REGISTER_TYPE_INVALID)
	}
	return &bbsuserv1.Register_Resp{}, s.authUsecase.Register(ctx, ucReq)
}
func (s *AuthService) Login(ctx context.Context, req *bbsuserv1.Login_Req) (*bbsuserv1.Login_Resp, error) {
	ucReq, err := s.validateLogin(req)
	if err != nil {
		return nil, err
	}
	resp, err := s.authUsecase.Login(ctx, ucReq)
	if err != nil {
		return nil, err
	}
	var account *bbsuserv1.Login_Resp_Account
	if resp.Account != nil {
		account = &bbsuserv1.Login_Resp_Account{}
		if profile := resp.Account.Profile; profile != nil {
			account.Basic = &bbsuserv1.Login_Resp_AccountBasic{
				Id:            profile.ID,
				Name:          profile.Name,
				Nickname:      profile.Nickname,
				Url:           profile.URL,
				AvatarUrl:     profile.AvatarURL,
				Introduction:  profile.Introduction,
				Status:        bbsuserv1enum.AccountStatus(profile.Status),
				Mbti:          profile.MBTI,
				FollowCount:   profile.FollowCount,
				FollowerCount: profile.FollowerCount,
			}
			if profile.CreatedAt != nil {
				account.Basic.CreatedAt = timestamppb.New(*profile.CreatedAt)
			}
			if profile.UpdatedAt != nil {
				account.Basic.UpdatedAt = timestamppb.New(*profile.UpdatedAt)
			}
		}
		if contact := resp.Account.Contact; contact != nil {
			account.Contact = &bbsuserv1.Login_Resp_AccountContact{
				UserId: contact.UserID,
				Email:  contact.Email,
				Phone:  contact.Phone,
			}
		}
	}
	reply := &bbsuserv1.Login_Resp{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		Account:      account,
	}
	if resp.AccessTokenExpiresAt != nil {
		reply.AccessTokenExpiresAt = timestamppb.New(*resp.AccessTokenExpiresAt)
	}
	if resp.RefreshTokenExpiresAt != nil {
		reply.RefreshTokenExpiresAt = timestamppb.New(*resp.RefreshTokenExpiresAt)
	}
	if resp.SessionExpiresAt != nil {
		reply.SessionExpiresAt = timestamppb.New(*resp.SessionExpiresAt)
	}
	return reply, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, req *bbsuserv1.RefreshToken_Req) (*bbsuserv1.RefreshToken_Resp, error) {
	token := strings.TrimSpace(req.GetRefreshToken())
	if token == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_REFRESH_TOKEN_REQUIRED)
	}
	resp, err := s.authUsecase.RefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}
	reply := &bbsuserv1.RefreshToken_Resp{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}
	if resp.AccessTokenExpiresAt != nil {
		reply.AccessTokenExpiresAt = timestamppb.New(*resp.AccessTokenExpiresAt)
	}
	if resp.RefreshTokenExpiresAt != nil {
		reply.RefreshTokenExpiresAt = timestamppb.New(*resp.RefreshTokenExpiresAt)
	}
	if resp.SessionExpiresAt != nil {
		reply.SessionExpiresAt = timestamppb.New(*resp.SessionExpiresAt)
	}
	return reply, nil
}

func (s *AuthService) Logout(ctx context.Context, req *bbsuserv1.Logout_Req) (*bbsuserv1.Logout_Resp, error) {
	token, ok := util.GetContextValue[string](ctx, constant.CtxToken)
	if !ok || token == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	return &bbsuserv1.Logout_Resp{}, s.authUsecase.Logout(ctx, token)
}

func (s *AuthService) CancelAccount(ctx context.Context, req *bbsuserv1.CancelAccount_Req) (*bbsuserv1.CancelAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if strings.TrimSpace(req.GetPassword()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	return &bbsuserv1.CancelAccount_Resp{}, s.authUsecase.CancelAccount(ctx, user.ID, req.GetPassword(), req.GetCode())
}

func (s *AuthService) validateLogin(req *bbsuserv1.Login_Req) (*usecase.LoginReq, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
	}
	loginType, ok := enum.LoginTypeMap.ToEnum(req.GetType())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_TYPE_INVALID)
	}
	out := &usecase.LoginReq{
		Type: loginType,
	}
	switch loginType {
	case enum.LoginTypePassword:
		cred := req.GetPasswordCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
		}
		account, err := s.normalizeLoginAccount(cred.GetAccount())
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(cred.GetPassword()) == "" {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
		}
		out.Account, out.Password, out.Code = account, cred.GetPassword(), strings.TrimSpace(cred.GetCode())
	case enum.LoginTypeEmail:
		cred := req.GetEmailCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
		}
		email, err := s.normalizeEmail(cred.GetEmail())
		if err != nil {
			return nil, err
		}
		code, err := s.normalizeCode(cred.GetCode())
		if err != nil {
			return nil, err
		}
		out.Email, out.Code = email, code
	case enum.LoginTypePhone:
		cred := req.GetPhoneCredential()
		if cred == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
		}
		phone, err := s.normalizePhone(cred.GetPhone())
		if err != nil {
			return nil, err
		}
		code, err := s.normalizeCode(cred.GetCode())
		if err != nil {
			return nil, err
		}
		out.Phone, out.Code = phone, code
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_TYPE_INVALID)
	}
	return out, nil
}

func (s *AuthService) normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || utf8.RuneCountInString(email) > 254 {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
	}
	return email, nil
}

func (s *AuthService) normalizePhone(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if !s.phoneRe.MatchString(phone) {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
	}
	return phone, nil
}

func (s *AuthService) normalizeName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	length := utf8.RuneCountInString(name)
	if length < 4 || length > 32 || !s.nameRe.MatchString(name) {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NAME_INVALID)
	}
	return name, nil
}

func (s *AuthService) normalizeNickname(nickname *string) (*string, error) {
	if nickname == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*nickname)
	length := utf8.RuneCountInString(value)
	if length < 2 || length > 32 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_NICKNAME_INVALID)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_NICKNAME_INVALID)
		}
	}
	return new(value), nil
}

func (s *AuthService) validatePassword(password string) error {
	if len(password) < 6 || len(password) > 64 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if r < '!' || r > '~' {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
		}
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	return nil
}

func (s *AuthService) normalizeCode(code string) (string, error) {
	code = strings.TrimSpace(code)
	if !s.codeRe.MatchString(code) {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID)
	}
	return code, nil
}

func (s *AuthService) normalizeLoginAccount(account string) (string, error) {
	account = strings.TrimSpace(account)
	if account == "" {
		return "", apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_LOGIN_CREDENTIAL_REQUIRED)
	}
	if strings.Contains(account, "@") {
		return s.normalizeEmail(account)
	}
	if s.phoneRe.MatchString(account) {
		return account, nil
	}
	return s.normalizeName(account)
}
