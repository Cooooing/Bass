package rpc

import (
	commonrpc "common/pkg/client/rpc"
	userv1 "common/proto/gen/user/v1"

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

func ProvideUserAuthClient(userClient *commonrpc.UserClient) userv1.AuthServiceClient {
	return userClient.Auth
}
