package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	bbseconomyenumv1 "common/proto/gen/bff_bbs/economy/enum/v1"
	bbsuserv1 "common/proto/gen/bff_bbs/user/v1"
	commonenums "common/proto/gen/common/enums/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"common/proto/gen/common/v1"
	economyv1enum "common/proto/gen/economy/enum/v1"
	"context"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"bff_bbs/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AccountService struct {
	bbsuserv1.UnimplementedAccountServiceServer
	accountUsecase *usecase.AccountUsecase
	phoneRe        *regexp.Regexp
	codeRe         *regexp.Regexp
	mbtiRe         *regexp.Regexp
}

func NewAccountService(accountUsecase *usecase.AccountUsecase) *AccountService {
	return &AccountService{
		accountUsecase: accountUsecase,
		phoneRe:        regexp.MustCompile(`^1[3-9]\d{9}$`),
		codeRe:         regexp.MustCompile("^[A-Za-z0-9]{6}$"),
		mbtiRe:         regexp.MustCompile("^[EI][NS][TF][JP](?:-[AT])?$"),
	}
}
func (s *AccountService) RegisterGrpc(gs *grpc.Server) {
}

func (s *AccountService) RegisterHTTP(hs *http.Server) {
	bbsuserv1.RegisterAccountServiceHTTPServer(hs, s)
}

func (s *AccountService) GetCurrentAccount(ctx context.Context, req *bbsuserv1.GetCurrentAccount_Req) (*bbsuserv1.GetCurrentAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	account, err := s.accountUsecase.GetCurrentAccount(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.GetCurrentAccount_Resp{
		Account: account,
	}, nil
}

func (s *AccountService) GetProfile(ctx context.Context, req *bbsuserv1.GetProfile_Req) (*bbsuserv1.GetProfile_Resp, error) {
	profile, err := s.accountUsecase.GetProfile(ctx, req.GetName(), s.accountIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.GetProfile_Resp{
		Profile: profile,
	}, nil
}

func (s *AccountService) ListPointRecords(ctx context.Context, req *bbsuserv1.ListPointRecords_Req) (*bbsuserv1.ListPointRecords_Resp, error) {
	if req == nil || strings.TrimSpace(req.GetName()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	language := commonenums.Language_LANGUAGE_ZH_CN
	if user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo); ok && user != nil && user.Language != commonenums.Language_LANGUAGE_UNSPECIFIED {
		language = user.Language
	}
	result, err := s.accountUsecase.ListProfilePointRecords(ctx, &usecase.ListProfilePointRecordsReq{Name: strings.TrimSpace(req.GetName()), ViewerID: s.accountIDFromContext(ctx), Page: commonmodel.PageReqFromProto(req.GetPage()), Language: language})
	if err != nil {
		return nil, err
	}
	rows := make([]*bbsuserv1.ListPointRecords_Resp_PointRecord, 0, len(result.Rows))
	for _, row := range result.Rows {
		item := &bbsuserv1.ListPointRecords_Resp_PointRecord{TypeLabel: row.TypeLabel, Direction: bbseconomyenumv1.EconomyRecordDirection(row.Direction), Amount: row.Amount, BalanceAfter: row.BalanceAfter}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		rows = append(rows, item)
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbsuserv1.ListPointRecords_Resp{Rows: rows, Page: page}, nil
}

func (s *AccountService) ListFollowing(ctx context.Context, req *bbsuserv1.ListFollowing_Req) (*bbsuserv1.ListFollowing_Resp, error) {
	return s.accountUsecase.ListFollowing(ctx, req.GetName(), s.accountIDFromContext(ctx), commonmodel.PageReqFromProto(req.GetPage()))
}

func (s *AccountService) ListFollowers(ctx context.Context, req *bbsuserv1.ListFollowers_Req) (*bbsuserv1.ListFollowers_Resp, error) {
	return s.accountUsecase.ListFollowers(ctx, req.GetName(), s.accountIDFromContext(ctx), commonmodel.PageReqFromProto(req.GetPage()))
}

func (s *AccountService) SearchMentionAccounts(ctx context.Context, req *bbsuserv1.SearchMentionAccounts_Req) (*bbsuserv1.SearchMentionAccounts_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	rows, page, err := s.accountUsecase.SearchMentionAccounts(ctx, user.ID, req.GetQuery(), commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.SearchMentionAccounts_Resp{Rows: rows, Page: page.ToProto()}, nil
}

func (s *AccountService) UpdateProfileAccount(ctx context.Context, req *bbsuserv1.UpdateProfileAccount_Req) (*bbsuserv1.UpdateProfileAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
	}

	if req.Nickname != nil {
		value := strings.TrimSpace(req.GetNickname())
		req.Nickname = new(value)
	}
	if req.Url != nil {
		value := strings.TrimSpace(req.GetUrl())
		parsed, err := url.ParseRequestURI(value)
		if (value != "" && (err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "")) || utf8.RuneCountInString(value) > 2048 {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
		}
		req.Url = new(value)
	}
	if req.Introduction != nil && utf8.RuneCountInString(req.GetIntroduction()) > 512 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
	}
	if req.Mbti != nil {
		value := strings.ToUpper(strings.TrimSpace(req.GetMbti()))
		if value != "" && !s.mbtiRe.MatchString(value) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_INVALID)
		}
		req.Mbti = new(value)
	}
	profile, err := s.accountUsecase.UpdateProfileAccount(ctx, &usecase.UpdateProfileAccountReq{
		UserID:       user.ID,
		Nickname:     req.Nickname,
		URL:          req.Url,
		Introduction: req.Introduction,
		Mbti:         req.Mbti,
	})
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.UpdateProfileAccount_Resp{
		Profile: profile,
	}, nil
}

func (s *AccountService) PrepareProfileImageUploadAccount(ctx context.Context, req *bbsuserv1.PrepareProfileImageUploadAccount_Req) (*bbsuserv1.PrepareProfileImageUploadAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_IMAGE_INVALID)
	}
	resp, err := s.accountUsecase.PrepareProfileImageUploadAccount(ctx, &usecase.PrepareProfileImageUploadAccountReq{
		UserID:   user.ID,
		Purpose:  req.GetPurpose(),
		Hash:     req.GetHash(),
		MimeType: req.GetMimeType(),
		Size:     req.GetSize(),
	})
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.PrepareProfileImageUploadAccount_Resp{AssetId: resp.AssetID, UploadUrl: resp.UploadURL, FormFields: resp.FormFields}, nil
}

func (s *AccountService) CompleteProfileImageUploadAccount(ctx context.Context, req *bbsuserv1.CompleteProfileImageUploadAccount_Req) (*bbsuserv1.CompleteProfileImageUploadAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil || req.GetHash() == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PROFILE_IMAGE_INVALID)
	}
	resp, err := s.accountUsecase.CompleteProfileImageUploadAccount(ctx, &usecase.CompleteProfileImageUploadAccountReq{UserID: user.ID, Hash: req.GetHash(), Purpose: req.GetPurpose()})
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.CompleteProfileImageUploadAccount_Resp{Profile: resp.Profile, ImageUrl: resp.ImageURL}, nil
}

func (s *AccountService) UpdatePasswordAccount(ctx context.Context, req *bbsuserv1.UpdatePasswordAccount_Req) (*bbsuserv1.UpdatePasswordAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	oldPassword := req.GetOldPassword()
	newPassword := req.GetNewPassword()
	if len(oldPassword) < 6 || len(oldPassword) > 64 || len(newPassword) < 6 || len(newPassword) > 64 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	var hasLetter, hasDigit bool
	for _, r := range newPassword {
		if r < '!' || r > '~' {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
		}
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PASSWORD_INVALID)
	}
	if err := s.accountUsecase.UpdatePasswordAccount(ctx, &usecase.UpdatePasswordAccountReq{
		UserID:      user.ID,
		OldPassword: oldPassword,
		NewPassword: newPassword,
	}); err != nil {
		return nil, err
	}
	return &bbsuserv1.UpdatePasswordAccount_Resp{}, nil
}

func (s *AccountService) UpdateEmailAccount(ctx context.Context, req *bbsuserv1.UpdateEmailAccount_Req) (*bbsuserv1.UpdateEmailAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
	}
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") || utf8.RuneCountInString(email) > 254 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_EMAIL_INVALID)
	}
	if !s.codeRe.MatchString(strings.TrimSpace(req.GetCode())) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID)
	}
	if err := s.accountUsecase.UpdateEmailAccount(ctx, &usecase.UpdateEmailAccountReq{
		UserID: user.ID,
		Email:  email,
		Code:   strings.TrimSpace(req.GetCode()),
	}); err != nil {
		return nil, err
	}
	return &bbsuserv1.UpdateEmailAccount_Resp{}, nil
}

func (s *AccountService) UpdatePhoneAccount(ctx context.Context, req *bbsuserv1.UpdatePhoneAccount_Req) (*bbsuserv1.UpdatePhoneAccount_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
	}
	phone := strings.TrimSpace(req.GetPhone())
	if !s.phoneRe.MatchString(phone) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_PHONE_INVALID)
	}
	if !s.codeRe.MatchString(strings.TrimSpace(req.GetCode())) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_VERIFICATION_CODE_INVALID)
	}
	if err := s.accountUsecase.UpdatePhoneAccount(ctx, &usecase.UpdatePhoneAccountReq{
		UserID: user.ID,
		Phone:  phone,
		Code:   strings.TrimSpace(req.GetCode()),
	}); err != nil {
		return nil, err
	}
	return &bbsuserv1.UpdatePhoneAccount_Resp{}, nil
}
func (s *AccountService) AvatarAccount(ctx context.Context, req *bbsuserv1.AvatarAccount_Req) (*bbsuserv1.AvatarAccount_Resp, error) {
	resp, err := s.accountUsecase.AvatarAccount(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.AvatarAccount_Resp{RawBody: &common.ImageResp{Data: resp.Data, ContentType: resp.ContentType}}, nil
}

func (s *AccountService) GetAccountEconomy(ctx context.Context, req *bbsuserv1.GetAccountEconomy_Req) (*bbsuserv1.GetAccountEconomy_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	account, err := s.accountUsecase.GetEconomyAccount(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.GetAccountEconomy_Resp{Balance: account.Balance, TotalIncome: account.TotalIncome, TotalExpense: account.TotalExpense}, nil
}

func (s *AccountService) TransferAccountPoints(ctx context.Context, req *bbsuserv1.TransferAccountPoints_Req) (*bbsuserv1.TransferAccountPoints_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil || req.GetAmount() <= 0 || strings.TrimSpace(req.GetTargetName()) == "" || strings.TrimSpace(req.GetIdempotencyKey()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_ECONOMY_AMOUNT_INVALID)
	}
	if utf8.RuneCountInString(req.GetRemark()) > 200 || utf8.RuneCountInString(req.GetIdempotencyKey()) > 128 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var remark *string
	if value := strings.TrimSpace(req.GetRemark()); value != "" {
		remark = new(value)
	}
	resp, err := s.accountUsecase.TransferPoints(ctx, &usecase.TransferAccountPointsReq{
		UserID:         user.ID,
		TargetName:     strings.TrimSpace(req.GetTargetName()),
		Amount:         req.GetAmount(),
		Remark:         remark,
		IdempotencyKey: strings.TrimSpace(req.GetIdempotencyKey()),
	})
	if err != nil {
		return nil, err
	}
	return &bbsuserv1.TransferAccountPoints_Resp{Balance: resp.Balance}, nil
}

func (s *AccountService) ListAccountEconomyRecords(ctx context.Context, req *bbsuserv1.ListAccountEconomyRecords_Req) (*bbsuserv1.ListAccountEconomyRecords_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_ECONOMY_RECORD_QUERY_INVALID)
	}
	var direction *economyv1enum.EconomyRecordDirection
	if req.Direction != nil {
		value := economyv1enum.EconomyRecordDirection(req.GetDirection())
		direction = &value
	}
	var recordType *economyv1enum.EconomyRecordType
	if req.RecordType != nil {
		value := economyv1enum.EconomyRecordType(req.GetRecordType())
		recordType = &value
	}
	resp, err := s.accountUsecase.ListEconomyRecords(ctx, &usecase.ListAccountEconomyRecordsReq{UserID: user.ID, Page: commonmodel.PageReqFromProto(req.GetPage()), Direction: direction, RecordType: recordType})
	if err != nil {
		return nil, err
	}
	rows := make([]*bbsuserv1.ListAccountEconomyRecords_Resp_Record, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		item := &bbsuserv1.ListAccountEconomyRecords_Resp_Record{Id: row.ID, TransactionNo: row.TransactionNo, RecordType: bbseconomyenumv1.EconomyRecordType(row.RecordType), Direction: bbseconomyenumv1.EconomyRecordDirection(row.Direction), Amount: row.Amount, BalanceBefore: row.BalanceBefore, BalanceAfter: row.BalanceAfter, Remark: row.Remark}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		rows = append(rows, item)
	}
	var page *common.PageResp
	if resp.Page != nil {
		page = resp.Page.ToProto()
	}
	return &bbsuserv1.ListAccountEconomyRecords_Resp{Rows: rows, Page: page}, nil
}

func (*AccountService) accountIDFromContext(ctx context.Context) int64 {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return 0
	}
	return user.ID
}
