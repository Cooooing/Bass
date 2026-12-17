package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	systemConfigurationService *SystemConfigurationService,
	articleService *ArticleService,
	articlePinService *ArticlePinService,
	articlePinManagementService *ArticlePinManagementService,
	statisticsService *StatisticsService,
	articleSearchService *ArticleSearchService,
	postscriptService *PostscriptService,
	domainService *DomainService,
	commentService *CommentService,
	tagService *TagService,
	outboxService *OutboxService,
	moonbreezeService *MoonbreezeService,
	tccArticleThankService *TCCArticleThankService,
	tccArticleRewardService *TCCArticleRewardService,
	tccArticlePinService *TCCArticlePinService,
	tccArticlePublishService *TCCArticlePublishService,
	tccCommentThankService *TCCCommentThankService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		systemConfigurationService,
		articleService,
		articlePinService,
		articlePinManagementService,
		statisticsService,
		articleSearchService,
		postscriptService,
		domainService,
		commentService,
		tagService,
		outboxService,
		moonbreezeService,
		tccArticleThankService,
		tccArticleRewardService,
		tccArticlePinService,
		tccArticlePublishService,
		tccCommentThankService,
	}
}
