package repository

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewAccountRepo,
	NewBanRecordRepo,
	NewCheckinRecordRepo,
	NewCheckinStatRepo,
	NewLivenessRecordRepo,
	NewLocationRepo,
	NewLoginLogRepo,
	NewOutboxEventRepo,
	NewPreferencesRepo,
	NewPrivacySettingRepo,
	NewRbacAPIRepo,
	NewRbacPermissionRepo,
	NewRbacRoleRepo,
	NewRelationRepo,
	NewTotpRepo,
)
