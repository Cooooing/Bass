package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewSystemConfigurationService,
	NewArticleService,
	NewArticlePinService,
	NewArticlePinManagementService,
	NewStatisticsService,
	NewArticleSearchService,
	NewPostscriptService,
	NewCommentService,
	NewDomainService,
	NewOutboxService,
	NewTagService,
	NewMoonbreezeService,
	NewTCCArticleThankService,
	NewTCCArticleRewardService,
	NewTCCArticlePinService,
	NewTCCArticlePublishService,
	NewTCCCommentThankService,
)
