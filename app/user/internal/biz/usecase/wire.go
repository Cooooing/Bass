package usecase

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewTokenUsecase, NewOutboxUsecase, NewAccountUsecase, NewAuthUsecase,
	NewRbacRoleUsecase, NewRbacPermissionUsecase, NewRbacAPIUsecase,
	NewRbacAuthorizationUsecase, NewPreferencesUsecase, NewPrivacySettingUsecase,
	NewLocationUsecase, NewRelationUsecase, NewTotpUsecase, NewEmailOtpUsecase,
	NewSmsOtpUsecase, NewCheckinUsecase, NewLivenessUsecase,
	NewTCCCheckinUsecase, NewTCCLivenessRewardUsecase,
)
