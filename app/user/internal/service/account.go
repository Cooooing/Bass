package service

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	cerrors "common/proto/gen/common/errors/v1"
	"common/proto/gen/common/v1"
	v1 "common/proto/gen/user/v1"
	"context"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"user/internal/biz/model"
	"user/internal/biz/usecase"
	"user/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AccountService struct {
	v1.UnimplementedAccountServiceServer
	accountUsecase *usecase.AccountUsecase
	phoneRe        *regexp.Regexp
	codeRe         *regexp.Regexp
	mbtiRe         *regexp.Regexp
}

func NewAccountService(
	accountUsecase *usecase.AccountUsecase,
) *AccountService {
	return &AccountService{
		accountUsecase: accountUsecase,
		phoneRe:        regexp.MustCompile(`^1[3-9]\d{9}$`),
		codeRe:         regexp.MustCompile("^[A-Za-z0-9]{6}$"),
		mbtiRe:         regexp.MustCompile("^[EI][NS][TF][JP](?:-[AT])?$"),
	}
}
func (s *AccountService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterAccountServiceServer(gs, s)
}

func (s *AccountService) RegisterHTTP(hs *http.Server) {
}

func (s *AccountService) EnsureAccount(ctx context.Context, req *v1.EnsureAccount_Req) (*v1.EnsureAccount_Resp, error) {
	if req == nil || strings.TrimSpace(req.GetName()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	userID, err := s.accountUsecase.EnsureAccount(ctx, &usecase.EnsureAccountReq{Name: req.GetName(), Password: req.GetPassword()})
	if err != nil {
		return nil, err
	}
	return &v1.EnsureAccount_Resp{UserId: userID}, nil
}

func (s *AccountService) GetAccount(ctx context.Context, req *v1.GetAccount_Req) (*v1.GetAccount_Resp, error) {
	req = util.OrDefault(req, &v1.GetAccount_Req{})
	var res *model.Account
	var err error
	if req.Name != nil {
		name := strings.ToLower(strings.TrimSpace(req.GetName()))
		if utf8.RuneCountInString(name) < 4 || utf8.RuneCountInString(name) > 32 || !regexp.MustCompile("^[a-z0-9]+(?:[-_][a-z0-9]+)*$").MatchString(name) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NAME_INVALID)
		}
		res, err = s.accountUsecase.GetByName(ctx, name)
	} else {
		if req.GetUserId() == 0 {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		res, err = s.accountUsecase.GetByUserID(ctx, req.GetUserId())
	}
	if err != nil {
		return nil, err
	}
	account := res
	basic := &v1.AccountBasic{
		Id:                account.ID,
		Name:              account.Name,
		Nickname:          account.Nickname,
		Url:               account.URL,
		AvatarAssetId:     account.AvatarAssetID,
		BackgroundAssetId: account.BackgroundAssetID,
		Introduction:      account.Introduction,
		FollowCount:       account.FollowCount,
		FollowerCount:     account.FollowerCount,
	}
	if account.Mbti != nil {
		basic.Mbti = account.Mbti
	}
	if account.Status != nil {
		basic.Status = enum.AccountStatusMap.MustToProto(*account.Status)
	}
	if account.CreatedAt != nil {
		basic.CreatedAt = timestamppb.New(*account.CreatedAt)
	}
	if account.UpdatedAt != nil {
		basic.UpdatedAt = timestamppb.New(*account.UpdatedAt)
	}
	replyAccount := &v1.AccountInfo{
		Basic: basic,
		Contact: &v1.AccountContact{
			UserId: account.ID,
			Email:  account.Email,
			Phone:  account.Phone,
		},
	}
	resp := &v1.GetAccount_Resp{Account: replyAccount}
	last, err := s.accountUsecase.LastSuccessLogin(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	if last != nil && last.CreatedAt != nil {
		resp.LastSuccessLoginAt = timestamppb.New(*last.CreatedAt)
	}
	return resp, nil
}

func (s *AccountService) ListAccounts(ctx context.Context, req *v1.ListAccounts_Req) (*v1.ListAccounts_Resp, error) {
	req = util.OrDefault(req, &v1.ListAccounts_Req{})
	query := util.OrDefault(req.GetQuery(), &v1.ListAccounts_Req_AccountQuery{})
	if len(query.GetUserIds()) == 0 && len(query.GetNames()) == 0 {
		return &v1.ListAccounts_Resp{
			Rows: []*v1.AccountInfo{},
		}, nil
	}
	res, err := s.accountUsecase.List(ctx, &model.AccountListQuery{UserIDs: query.GetUserIds(), Names: query.GetNames(), ExcludedUserIDs: query.GetExcludedUserIds()})
	if err != nil {
		return nil, err
	}
	accounts := res
	rows := make([]*v1.AccountInfo, 0, len(accounts))
	for _, account := range accounts {
		basic := &v1.AccountBasic{
			Id:                account.ID,
			Name:              account.Name,
			Nickname:          account.Nickname,
			Url:               account.URL,
			AvatarAssetId:     account.AvatarAssetID,
			BackgroundAssetId: account.BackgroundAssetID,
			Introduction:      account.Introduction,
			FollowCount:       account.FollowCount,
			FollowerCount:     account.FollowerCount,
		}
		if account.Mbti != nil {
			basic.Mbti = account.Mbti
		}
		if account.Status != nil {
			basic.Status = enum.AccountStatusMap.MustToProto(*account.Status)
		}
		if account.CreatedAt != nil {
			basic.CreatedAt = timestamppb.New(*account.CreatedAt)
		}
		if account.UpdatedAt != nil {
			basic.UpdatedAt = timestamppb.New(*account.UpdatedAt)
		}
		replyAccount := &v1.AccountInfo{
			Basic: basic,
			Contact: &v1.AccountContact{
				UserId: account.ID,
				Email:  account.Email,
				Phone:  account.Phone,
			},
		}
		rows = append(rows, replyAccount)
	}
	return &v1.ListAccounts_Resp{
		Rows: rows,
	}, nil
}

func (s *AccountService) MapAccounts(ctx context.Context, req *v1.MapAccounts_Req) (*v1.MapAccounts_Resp, error) {
	req = util.OrDefault(req, &v1.MapAccounts_Req{})
	query := util.OrDefault(req.GetQuery(), &v1.MapAccounts_Req_AccountQuery{})
	if len(query.GetUserIds()) == 0 && len(query.GetNames()) == 0 {
		return &v1.MapAccounts_Resp{
			Accounts: map[int64]*v1.AccountInfo{},
		}, nil
	}
	res, err := s.accountUsecase.Map(ctx, &model.AccountListQuery{UserIDs: query.GetUserIds(), Names: query.GetNames(), ExcludedUserIDs: query.GetExcludedUserIds()})
	if err != nil {
		return nil, err
	}
	accounts := res
	rows := make(map[int64]*v1.AccountInfo, len(accounts))
	for userID, account := range accounts {
		basic := &v1.AccountBasic{
			Id:                account.ID,
			Name:              account.Name,
			Nickname:          account.Nickname,
			Url:               account.URL,
			AvatarAssetId:     account.AvatarAssetID,
			BackgroundAssetId: account.BackgroundAssetID,
			Introduction:      account.Introduction,
			FollowCount:       account.FollowCount,
			FollowerCount:     account.FollowerCount,
		}
		if account.Mbti != nil {
			basic.Mbti = account.Mbti
		}
		if account.Status != nil {
			basic.Status = enum.AccountStatusMap.MustToProto(*account.Status)
		}
		if account.CreatedAt != nil {
			basic.CreatedAt = timestamppb.New(*account.CreatedAt)
		}
		if account.UpdatedAt != nil {
			basic.UpdatedAt = timestamppb.New(*account.UpdatedAt)
		}
		replyAccount := &v1.AccountInfo{
			Basic: basic,
			Contact: &v1.AccountContact{
				UserId: account.ID,
				Email:  account.Email,
				Phone:  account.Phone,
			},
		}
		rows[userID] = replyAccount
	}
	return &v1.MapAccounts_Resp{
		Accounts: rows,
	}, nil
}

func (s *AccountService) SearchMentionAccounts(ctx context.Context, req *v1.SearchMentionAccounts_Req) (*v1.SearchMentionAccounts_Resp, error) {
	req = util.OrDefault(req, &v1.SearchMentionAccounts_Req{})
	result, err := s.accountUsecase.SearchMention(ctx, req.GetQuery(), commonmodel.PageReqFromProto(req.GetPage()), req.GetExcludedUserIds())
	if err != nil {
		return nil, err
	}
	rows := make([]*v1.AccountBasic, 0, len(result.Rows))
	for _, account := range result.Rows {
		if account == nil {
			continue
		}
		row := &v1.AccountBasic{
			Id:                account.ID,
			Name:              account.Name,
			Nickname:          account.Nickname,
			Url:               account.URL,
			AvatarAssetId:     account.AvatarAssetID,
			BackgroundAssetId: account.BackgroundAssetID,
			Introduction:      account.Introduction,
			FollowCount:       account.FollowCount,
			FollowerCount:     account.FollowerCount,
		}
		if account.Status != nil {
			row.Status = enum.AccountStatusMap.MustToProto(*account.Status)
		}
		if account.CreatedAt != nil {
			row.CreatedAt = timestamppb.New(*account.CreatedAt)
		}
		if account.UpdatedAt != nil {
			row.UpdatedAt = timestamppb.New(*account.UpdatedAt)
		}
		rows = append(rows, row)
	}
	return &v1.SearchMentionAccounts_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}

func (s *AccountService) PageAccounts(ctx context.Context, req *v1.PageAccounts_Req) (*v1.PageAccounts_Resp, error) {
	req = util.OrDefault(req, &v1.PageAccounts_Req{})
	filter := &model.AccountPageQuery{ID: req.Id, IDAfter: req.IdAfter, Name: s.trimOptional(req.Name), Nickname: s.trimOptional(req.Nickname), Email: s.trimOptional(req.Email), Phone: s.trimOptional(req.Phone), EmailConfigured: req.EmailConfigured}
	if req.Status != nil {
		status, ok := enum.AccountStatusMap.ToEnum(req.GetStatus())
		if !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		filter.Status = &status
	}
	result, err := s.accountUsecase.Page(ctx, filter, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*v1.AccountInfo, 0, len(result.Rows))
	for _, account := range result.Rows {
		if account == nil {
			continue
		}
		basic := &v1.AccountBasic{Id: account.ID, Name: account.Name, Nickname: account.Nickname, AvatarAssetId: account.AvatarAssetID}
		if account.Status != nil {
			basic.Status = enum.AccountStatusMap.MustToProto(*account.Status)
		}
		if account.CreatedAt != nil {
			basic.CreatedAt = timestamppb.New(*account.CreatedAt)
		}
		rows = append(rows, &v1.AccountInfo{Basic: basic, Contact: &v1.AccountContact{UserId: account.ID, Email: account.Email, Phone: account.Phone}})
	}
	return &v1.PageAccounts_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}

func (s *AccountService) trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *AccountService) UpdateProfileAccount(ctx context.Context, req *v1.UpdateProfileAccount_Req) (*v1.UpdateProfileAccount_Resp, error) {
	req = util.OrDefault(req, &v1.UpdateProfileAccount_Req{})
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
		req.Nickname = new(value)
	}
	if req.Url != nil {
		value := strings.TrimSpace(req.GetUrl())
		if value != "" {
			parsed, err := url.ParseRequestURI(value)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || utf8.RuneCountInString(value) > 2048 {
				return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
			}
		}
		req.Url = new(value)
	}
	var mbti *string
	clearMBTI := false
	if req.Mbti != nil {
		value := strings.ToUpper(strings.TrimSpace(req.GetMbti()))
		switch {
		case value == "":
			clearMBTI = true
		case !s.mbtiRe.MatchString(value):
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
		default:
			mbti = new(value)
		}
	}
	res, err := s.accountUsecase.UpdateProfile(ctx, &model.AccountProfileUpdate{
		UserID:            req.GetUserId(),
		AvatarAssetID:     req.AvatarAssetId,
		BackgroundAssetID: req.BackgroundAssetId,
		Nickname:          req.Nickname,
		URL:               req.Url,
		Introduction:      req.Introduction,
		Mbti:              mbti,
		ClearMBTI:         clearMBTI,
	})
	if err != nil {
		return nil, err
	}
	account := res
	basic := &v1.AccountBasic{
		Id:                account.ID,
		Name:              account.Name,
		Nickname:          account.Nickname,
		Url:               account.URL,
		AvatarAssetId:     account.AvatarAssetID,
		BackgroundAssetId: account.BackgroundAssetID,
		Introduction:      account.Introduction,
		FollowCount:       account.FollowCount,
		FollowerCount:     account.FollowerCount,
	}
	if account.Mbti != nil {
		basic.Mbti = account.Mbti
	}
	if account.Status != nil {
		basic.Status = enum.AccountStatusMap.MustToProto(*account.Status)
	}
	if account.CreatedAt != nil {
		basic.CreatedAt = timestamppb.New(*account.CreatedAt)
	}
	if account.UpdatedAt != nil {
		basic.UpdatedAt = timestamppb.New(*account.UpdatedAt)
	}
	return &v1.UpdateProfileAccount_Resp{
		Account: basic,
	}, nil
}

func (s *AccountService) UpdatePasswordAccount(ctx context.Context, req *v1.UpdatePasswordAccount_Req) (*v1.UpdatePasswordAccount_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	oldPassword := req.GetOldPassword()
	newPassword := req.GetNewPassword()
	if len(oldPassword) < 6 || len(oldPassword) > 64 || len(newPassword) < 6 || len(newPassword) > 64 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var hasLetter, hasDigit bool
	for _, r := range newPassword {
		if r < '!' || r > '~' {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.accountUsecase.UpdatePassword(ctx, &usecase.UpdateAccountPasswordReq{
		UserID:      req.GetUserId(),
		OldPassword: oldPassword,
		NewPassword: newPassword,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdatePasswordAccount_Resp{}, nil
}

func (s *AccountService) UpdateEmailAccount(ctx context.Context, req *v1.UpdateEmailAccount_Req) (*v1.UpdateEmailAccount_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") || utf8.RuneCountInString(email) > 254 || !s.codeRe.MatchString(strings.TrimSpace(req.GetCode())) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.accountUsecase.UpdateEmail(ctx, &usecase.UpdateAccountEmailReq{
		UserID: req.GetUserId(),
		Email:  email,
		Code:   strings.TrimSpace(req.GetCode()),
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateEmailAccount_Resp{}, nil
}

func (s *AccountService) UpdatePhoneAccount(ctx context.Context, req *v1.UpdatePhoneAccount_Req) (*v1.UpdatePhoneAccount_Resp, error) {
	if req == nil || req.GetUserId() == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	phone := strings.TrimSpace(req.GetPhone())
	if !s.phoneRe.MatchString(phone) || !s.codeRe.MatchString(strings.TrimSpace(req.GetCode())) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.accountUsecase.UpdatePhone(ctx, &usecase.UpdateAccountPhoneReq{
		UserID: req.GetUserId(),
		Phone:  phone,
		Code:   strings.TrimSpace(req.GetCode()),
	}); err != nil {
		return nil, err
	}
	return &v1.UpdatePhoneAccount_Resp{}, nil
}
func (s *AccountService) AvatarAccount(ctx context.Context, req *v1.AvatarAccount_Req) (*v1.AvatarAccount_Resp, error) {
	res, err := s.accountUsecase.Avatar(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &v1.AvatarAccount_Resp{RawBody: &common.ImageResp{Data: res, ContentType: "image/png"}}, nil
}
