package usecase

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewArticleAccessUsecase, NewArticlePinUsecase, NewArticleRewardUsecase,
	NewArticleSearchUsecase, NewArticleThankUsecase, NewArticleUsecase,
	NewCommentAccessUsecase, NewCommentThankUsecase, NewCommentUsecase, NewContentUsecase,
	NewMoonbreezeUsecase, NewOutboxUsecase, NewPostscriptUsecase, NewStatisticsUsecase,
	NewSystemConfigurationUsecase, NewTagUsecase, NewTCCArticlePinUsecase,
	NewTCCArticlePublishUsecase, NewTCCArticleRewardUsecase, NewTCCArticleThankUsecase,
	NewTCCCommentThankUsecase,
)
