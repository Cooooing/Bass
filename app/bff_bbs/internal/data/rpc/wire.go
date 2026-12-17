package rpc

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewAccountClient,
	NewAssetClient,
	NewAuthClient,
	NewBadgeClient,
	NewContentArticleClient,
	NewContentCommentClient,
	NewContentDomainClient,
	NewContentMoonbreezeClient,
	NewContentPostscriptClient,
	NewContentTagClient,
	NewEconomyClient,
	NewHolidayRepo,
	NewIPResolutionClient,
	NewLivenessClient,
	NewLocationClient,
	NewNotificationClient,
	NewOtpClient,
	NewPreferencesClient,
	NewPrivacySettingClient,
	NewRelationClient,
	NewSystemConfigurationClient,
	ProvideUserAuthClient,
)
