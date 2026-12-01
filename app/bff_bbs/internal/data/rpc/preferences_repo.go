package rpc

import (
	"common/pkg/client/rpc"
	commonenums "common/proto/gen/common/enums/v1"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.PreferencesClient = (*PreferencesClient)(nil)

type PreferencesClient struct {
	userClient *rpc.UserClient
}

func NewPreferencesClient(
	userClient *rpc.UserClient,
) contractrpc.PreferencesClient {
	return &PreferencesClient{
		userClient: userClient,
	}
}

func (r *PreferencesClient) GetCurrentPreferences(ctx context.Context, userID int64) (*contractrpc.Preference, error) {
	reply, err := r.userClient.Preferences.GetPreferences(ctx, &userv1.GetPreferences_Req{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	preferences := reply.GetPreferences()
	var out *contractrpc.Preference
	if preferences != nil {
		out = &contractrpc.Preference{
			UserID:      preferences.GetUserId(),
			Language:    int32(preferences.GetLanguage()),
			Timezone:    preferences.Timezone,
			Theme:       preferences.Theme,
			MobileTheme: preferences.MobileTheme,
		}
	}
	return out, nil
}

func (r *PreferencesClient) UpdateCurrentPreferences(ctx context.Context, req *contractrpc.UpdateCurrentPreferencesReq) (*contractrpc.Preference, error) {
	updateReq := &userv1.UpdatePreferences_Req{
		UserId:      req.UserID,
		Timezone:    req.Timezone,
		Theme:       req.Theme,
		MobileTheme: req.MobileTheme,
	}
	if req.Language != nil {
		updateReq.Language = new(commonenums.Language(*req.Language))
	}
	reply, err := r.userClient.Preferences.UpdatePreferences(ctx, updateReq)
	if err != nil {
		return nil, err
	}
	preferences := reply.GetPreferences()
	var out *contractrpc.Preference
	if preferences != nil {
		out = &contractrpc.Preference{
			UserID:      preferences.GetUserId(),
			Language:    int32(preferences.GetLanguage()),
			Timezone:    preferences.Timezone,
			Theme:       preferences.Theme,
			MobileTheme: preferences.MobileTheme,
		}
	}
	return out, nil
}
