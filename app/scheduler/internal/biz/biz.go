package biz

import (
	"scheduler/internal/biz/usecase"
	"scheduler/internal/biz/usecase/task"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	task.NewNoop,
	task.NewUserUnbanAccounts,
	task.NewUserSettleLiveness,
	task.NewUserOutboxPublishBatch,
	task.NewContentOutboxPublishBatch,
	task.NewContentPublishScheduledArticles,
	task.NewContentFlushArticleViews,
	task.NewContentDrawArticleLotteries,
	task.NewContentFinishArticlePolls,
	task.NewContentExpireArticlePins,
	task.NewPlatformRefreshHoliday,
	task.NewPlatformRefreshIPData,
	ProvideTasks,
	usecase.NewScheduledTaskUsecase,
	usecase.NewDelayedTaskUsecase,
)

func ProvideTasks(
	noop *task.Noop,
	userUnbanAccounts *task.UserUnbanAccounts,
	userSettleLiveness *task.UserSettleLiveness,
	userOutboxPublishBatch *task.UserOutboxPublishBatch,
	contentOutboxPublishBatch *task.ContentOutboxPublishBatch,
	contentPublishScheduledArticles *task.ContentPublishScheduledArticles,
	contentFlushArticleViews *task.ContentFlushArticleViews,
	contentDrawArticleLotteries *task.ContentDrawArticleLotteries,
	contentFinishArticlePolls *task.ContentFinishArticlePolls,
	contentExpireArticlePins *task.ContentExpireArticlePins,
	platformRefreshHoliday *task.PlatformRefreshHoliday,
	platformRefreshIPData *task.PlatformRefreshIPData,
) map[string]task.Task {
	return map[string]task.Task{
		noop.HandlerName().String():                            noop,
		userUnbanAccounts.HandlerName().String():               userUnbanAccounts,
		userSettleLiveness.HandlerName().String():              userSettleLiveness,
		userOutboxPublishBatch.HandlerName().String():          userOutboxPublishBatch,
		contentOutboxPublishBatch.HandlerName().String():       contentOutboxPublishBatch,
		contentPublishScheduledArticles.HandlerName().String(): contentPublishScheduledArticles,
		contentFlushArticleViews.HandlerName().String():        contentFlushArticleViews,
		contentDrawArticleLotteries.HandlerName().String():     contentDrawArticleLotteries,
		contentFinishArticlePolls.HandlerName().String():       contentFinishArticlePolls,
		contentExpireArticlePins.HandlerName().String():        contentExpireArticlePins,
		platformRefreshHoliday.HandlerName().String():          platformRefreshHoliday,
		platformRefreshIPData.HandlerName().String():           platformRefreshIPData,
	}
}
