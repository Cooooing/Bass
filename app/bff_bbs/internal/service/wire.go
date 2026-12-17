package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewAuthService,
	NewAccountService,
	NewRelationService,
	NewPreferencesService,
	NewPrivacySettingService,
	NewLocationService,
	NewOtpService,
	NewLivenessService,
	NewSystemConfigurationService,
	NewContentArticleService,
	NewContentArticleSearchService,
	NewContentPostscriptService,
	NewContentCommentService,
	NewContentDomainService,
	NewContentTagService,
	NewNotificationService,
	NewContentMoonbreezeService,
	NewHolidayService,
	NewRealtimeService,
	NewPrivateChatService,
	NewGlobalChatService,
	NewEmojiService,
	NewAssetService,
	NewBadgePreviewService,
)
