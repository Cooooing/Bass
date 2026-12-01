package biz

import (
	"user/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.NewTokenUsecase,
	usecase.NewOutboxUsecase,
	usecase.NewAccountUsecase,
	usecase.NewAuthUsecase,
	usecase.NewRbacRoleUsecase,
	usecase.NewRbacPermissionUsecase,
	usecase.NewRbacAPIUsecase,
	usecase.NewRbacAuthorizationUsecase,
	usecase.NewPreferencesUsecase,
	usecase.NewPrivacySettingUsecase,
	usecase.NewLocationUsecase,
	usecase.NewRelationUsecase,
	usecase.NewTotpUsecase,
	usecase.NewEmailOtpUsecase,
	usecase.NewSmsOtpUsecase,
	usecase.NewCheckinUsecase,
	usecase.NewLivenessUsecase,
	usecase.NewTCCCheckinUsecase,
	usecase.NewTCCLivenessRewardUsecase,
)
