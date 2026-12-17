package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewAuthService,
	NewRbacRoleService,
	NewRbacPermissionService,
	NewRbacAPIService,
	NewRbacAuthorizationService,
	NewAccountService,
	NewPreferencesService,
	NewPrivacySettingService,
	NewLocationService,
	NewRelationService,
	NewOtpService,
	NewOutboxService,
	NewLivenessService,
	NewTCCCheckinService,
	NewTCCLivenessRewardService,
)
