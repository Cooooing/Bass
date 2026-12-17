package handler

import (
	commonenum "common/pkg/enum"

	"notify/internal/biz/usecase"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewArticleAcceptedAnswerHandler,
	NewArticleCollectedHandler,
	NewArticleLikedHandler,
	NewArticleLotteryWonHandler,
	NewArticleMentionedHandler,
	NewArticlePinStatusHandler,
	NewArticlePublishedHandler,
	NewArticleRewardedHandler,
	NewArticleThankedHandler,
	NewArticleWatchAnswerAcceptedHandler,
	NewArticleWatchCommentPublishedHandler,
	NewArticleWatchCreatedHandler,
	NewArticleWatchLotteryDrawnHandler,
	NewArticleWatchPollEndedHandler,
	NewArticleWatchPostscriptAddedHandler,
	NewCommentLikedHandler,
	NewCommentMentionedHandler,
	NewCommentPublishedHandler,
	NewCommentThankedHandler,
	NewEmailAnnouncementDeliveryHandler,
	NewGlobalChatMentionedHandler,
	NewPostscriptMentionedHandler,
	NewStationAnnouncementDeliveryHandler,
	NewUserFollowHandler,
	NewUserRegisterHandler,
	NewUserVerificationCodeHandler,
	ProvideEventHandlers,
	ProvideEventMaxAttempts,
	ProvideNotificationTemplateProviders,
)

func ProvideEventHandlers(
	articleAcceptedAnswer *ArticleAcceptedAnswerHandler,
	articleCollected *ArticleCollectedHandler,
	articleLiked *ArticleLikedHandler,
	articleLotteryWon *ArticleLotteryWonHandler,
	articleMentioned *ArticleMentionedHandler,
	articlePinStatus *ArticlePinStatusHandler,
	articlePublished *ArticlePublishedHandler,
	articleRewarded *ArticleRewardedHandler,
	articleThanked *ArticleThankedHandler,
	articleWatchAnswerAccepted *ArticleWatchAnswerAcceptedHandler,
	articleWatchCommentPublished *ArticleWatchCommentPublishedHandler,
	articleWatchCreated *ArticleWatchCreatedHandler,
	articleWatchLotteryDrawn *ArticleWatchLotteryDrawnHandler,
	articleWatchPollEnded *ArticleWatchPollEndedHandler,
	articleWatchPostscriptAdded *ArticleWatchPostscriptAddedHandler,
	commentLiked *CommentLikedHandler,
	commentMentioned *CommentMentionedHandler,
	commentPublished *CommentPublishedHandler,
	commentThanked *CommentThankedHandler,
	emailAnnouncementDelivery *EmailAnnouncementDeliveryHandler,
	globalChatMentioned *GlobalChatMentionedHandler,
	postscriptMentioned *PostscriptMentionedHandler,
	stationAnnouncementDelivery *StationAnnouncementDeliveryHandler,
	userFollow *UserFollowHandler,
	userRegister *UserRegisterHandler,
	userVerificationCode *UserVerificationCodeHandler,
) map[commonenum.EventSubject][]usecase.EventHandler {
	return map[commonenum.EventSubject][]usecase.EventHandler{
		commonenum.EventSubjectContentArticleCollect:            {articleCollected},
		commonenum.EventSubjectContentArticleLike:               {articleLiked},
		commonenum.EventSubjectContentArticlePublish:            {articlePublished, articleMentioned},
		commonenum.EventSubjectContentArticleThank:              {articleThanked},
		commonenum.EventSubjectContentArticleReward:             {articleRewarded},
		commonenum.EventSubjectContentArticleAdminPinned:        {articlePinStatus},
		commonenum.EventSubjectContentArticleAdminUnpinned:      {articlePinStatus},
		commonenum.EventSubjectContentArticleWatch:              {articleWatchCreated},
		commonenum.EventSubjectContentArticleAcceptAnswer:       {articleAcceptedAnswer, articleWatchAnswerAccepted},
		commonenum.EventSubjectContentArticleLotteryWon:         {articleLotteryWon},
		commonenum.EventSubjectContentArticleLotteryDrawn:       {articleWatchLotteryDrawn},
		commonenum.EventSubjectContentArticlePollEnded:          {articleWatchPollEnded},
		commonenum.EventSubjectContentArticlePostscriptAdd:      {articleWatchPostscriptAdded, postscriptMentioned},
		commonenum.EventSubjectContentCommentLike:               {commentLiked},
		commonenum.EventSubjectContentCommentThank:              {commentThanked},
		commonenum.EventSubjectContentCommentPublish:            {commentPublished, articleWatchCommentPublished, commentMentioned},
		commonenum.EventSubjectIMGlobalChatMessageCreated:       {globalChatMentioned},
		commonenum.EventSubjectUserFollow:                       {userFollow},
		commonenum.EventSubjectUserRegister:                     {userRegister},
		commonenum.EventSubjectUserEmailVerificationCode:        {userVerificationCode},
		commonenum.EventSubjectUserPhoneVerificationCode:        {userVerificationCode},
		commonenum.EventSubjectNotifyStationAnnouncementDeliver: {stationAnnouncementDelivery},
		commonenum.EventSubjectNotifyEmailAnnouncementDeliver:   {emailAnnouncementDelivery},
	}
}

func ProvideEventMaxAttempts() map[commonenum.EventSubject]int32 {
	return map[commonenum.EventSubject]int32{
		commonenum.EventSubjectNotifyStationAnnouncementDeliver: 1,
		commonenum.EventSubjectNotifyEmailAnnouncementDeliver:   1,
	}
}

func ProvideNotificationTemplateProviders(
	articleAcceptedAnswer *ArticleAcceptedAnswerHandler,
	articleCollected *ArticleCollectedHandler,
	articleLiked *ArticleLikedHandler,
	articleLotteryWon *ArticleLotteryWonHandler,
	articleMentioned *ArticleMentionedHandler,
	articlePinStatus *ArticlePinStatusHandler,
	articlePublished *ArticlePublishedHandler,
	articleRewarded *ArticleRewardedHandler,
	articleThanked *ArticleThankedHandler,
	articleWatchAnswerAccepted *ArticleWatchAnswerAcceptedHandler,
	articleWatchCommentPublished *ArticleWatchCommentPublishedHandler,
	articleWatchCreated *ArticleWatchCreatedHandler,
	articleWatchLotteryDrawn *ArticleWatchLotteryDrawnHandler,
	articleWatchPollEnded *ArticleWatchPollEndedHandler,
	articleWatchPostscriptAdded *ArticleWatchPostscriptAddedHandler,
	commentLiked *CommentLikedHandler,
	commentMentioned *CommentMentionedHandler,
	commentPublished *CommentPublishedHandler,
	commentThanked *CommentThankedHandler,
	globalChatMentioned *GlobalChatMentionedHandler,
	postscriptMentioned *PostscriptMentionedHandler,
	userFollow *UserFollowHandler,
	userRegister *UserRegisterHandler,
	userVerificationCode *UserVerificationCodeHandler,
) []usecase.NotificationTemplateProvider {
	return []usecase.NotificationTemplateProvider{
		articleAcceptedAnswer, articleCollected, articleLiked, articleLotteryWon, articleMentioned,
		articlePinStatus, articlePublished, articleRewarded, articleThanked, articleWatchAnswerAccepted,
		articleWatchCommentPublished, articleWatchCreated, articleWatchLotteryDrawn, articleWatchPollEnded,
		articleWatchPostscriptAdded, commentLiked, commentMentioned, commentPublished, commentThanked,
		globalChatMentioned, postscriptMentioned, userFollow, userRegister, userVerificationCode,
	}
}
