package usecase

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewAuthUsecase, NewAccountUsecase, NewPreferencesUsecase, NewPrivacySettingUsecase,
	NewLocationUsecase, NewRelationUsecase, NewOtpUsecase, NewLivenessUsecase,
	NewSystemConfigurationUsecase, NewContentArticleUsecase, NewContentPostscriptUsecase,
	NewContentCommentUsecase, NewContentDomainUsecase, NewContentTagUsecase,
	NewNotificationUsecase, NewContentMoonbreezeUsecase, NewHolidayUsecase,
	NewRealtimeUsecase, NewIMUsecase, NewEmojiUsecase, NewAssetUsecase, NewBadgePreviewUsecase,
)
