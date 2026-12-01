package usecase

import (
	bbsuserv1 "common/proto/gen/bff_bbs/user/v1"
	commonenums "common/proto/gen/common/enums/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

type PreferencesUsecase struct {
	preferencesClient contractrpc.PreferencesClient
}

func NewPreferencesUsecase(
	preferencesClient contractrpc.PreferencesClient,
) *PreferencesUsecase {
	return &PreferencesUsecase{
		preferencesClient: preferencesClient,
	}
}

func (u *PreferencesUsecase) GetCurrentPreferences(ctx context.Context, userID int64) (*bbsuserv1.GetCurrentPreferences_Resp_Preference, error) {
	reply, err := u.preferencesClient.GetCurrentPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	var preference *bbsuserv1.GetCurrentPreferences_Resp_Preference
	if row := reply; row != nil {
		preference = &bbsuserv1.GetCurrentPreferences_Resp_Preference{
			UserId:      row.UserID,
			Language:    commonenums.Language(row.Language),
			Timezone:    row.Timezone,
			Theme:       row.Theme,
			MobileTheme: row.MobileTheme,
		}
	}
	return preference, nil
}

type UpdateCurrentPreferencesReq struct {
	UserID      int64
	Timezone    *string
	Theme       *string
	MobileTheme *string
	Language    *commonenums.Language
}

func (u *PreferencesUsecase) UpdateCurrentPreferences(ctx context.Context, req *UpdateCurrentPreferencesReq) (*bbsuserv1.UpdateCurrentPreferences_Resp_Preference, error) {
	var language *int32
	if req.Language != nil {
		language = new(int32(*req.Language))
	}
	reply, err := u.preferencesClient.UpdateCurrentPreferences(ctx, &contractrpc.UpdateCurrentPreferencesReq{
		UserID:      req.UserID,
		Timezone:    req.Timezone,
		Theme:       req.Theme,
		MobileTheme: req.MobileTheme,
		Language:    language,
	})
	if err != nil {
		return nil, err
	}
	var preference *bbsuserv1.UpdateCurrentPreferences_Resp_Preference
	if row := reply; row != nil {
		preference = &bbsuserv1.UpdateCurrentPreferences_Resp_Preference{
			UserId:      row.UserID,
			Language:    commonenums.Language(row.Language),
			Timezone:    row.Timezone,
			Theme:       row.Theme,
			MobileTheme: row.MobileTheme,
		}
	}
	return preference, nil
}
