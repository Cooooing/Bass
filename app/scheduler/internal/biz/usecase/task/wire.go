package task

import (
	"scheduler/internal/biz/usecase"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewNoop,
	NewUserUnbanAccounts,
	NewUserSettleLiveness,
	NewUserOutboxPublishBatch,
	NewContentOutboxPublishBatch,
	NewContentPublishScheduledArticles,
	NewContentFlushArticleViews,
	NewContentDrawArticleLotteries,
	NewContentFinishArticlePolls,
	NewContentExpireArticlePins,
	NewPlatformRefreshHoliday,
	NewPlatformRefreshIPData,
	NewNotifyDeliverStationAnnouncement,
	NewNotifyDeliverEmailAnnouncement,
	NewNotifyOutboxPublishBatch,
	NewSchedulerRefreshDelayedSchedules,
	ProvideTasks,
)

func ProvideTasks(
	noop *Noop,
	userUnbanAccounts *UserUnbanAccounts,
	userSettleLiveness *UserSettleLiveness,
	userOutboxPublishBatch *UserOutboxPublishBatch,
	contentOutboxPublishBatch *ContentOutboxPublishBatch,
	contentPublishScheduledArticles *ContentPublishScheduledArticles,
	contentFlushArticleViews *ContentFlushArticleViews,
	contentDrawArticleLotteries *ContentDrawArticleLotteries,
	contentFinishArticlePolls *ContentFinishArticlePolls,
	contentExpireArticlePins *ContentExpireArticlePins,
	platformRefreshHoliday *PlatformRefreshHoliday,
	platformRefreshIPData *PlatformRefreshIPData,
	notifyDeliverStationAnnouncement *NotifyDeliverStationAnnouncement,
	notifyDeliverEmailAnnouncement *NotifyDeliverEmailAnnouncement,
	notifyOutboxPublishBatch *NotifyOutboxPublishBatch,
	schedulerRefreshDelayedSchedules *SchedulerRefreshDelayedSchedules,
) map[string]usecase.Task {
	return map[string]usecase.Task{
		noop.HandlerName().String():                             noop,
		userUnbanAccounts.HandlerName().String():                userUnbanAccounts,
		userSettleLiveness.HandlerName().String():               userSettleLiveness,
		userOutboxPublishBatch.HandlerName().String():           userOutboxPublishBatch,
		contentOutboxPublishBatch.HandlerName().String():        contentOutboxPublishBatch,
		contentPublishScheduledArticles.HandlerName().String():  contentPublishScheduledArticles,
		contentFlushArticleViews.HandlerName().String():         contentFlushArticleViews,
		contentDrawArticleLotteries.HandlerName().String():      contentDrawArticleLotteries,
		contentFinishArticlePolls.HandlerName().String():        contentFinishArticlePolls,
		contentExpireArticlePins.HandlerName().String():         contentExpireArticlePins,
		platformRefreshHoliday.HandlerName().String():           platformRefreshHoliday,
		platformRefreshIPData.HandlerName().String():            platformRefreshIPData,
		notifyDeliverStationAnnouncement.HandlerName().String(): notifyDeliverStationAnnouncement,
		notifyDeliverEmailAnnouncement.HandlerName().String():   notifyDeliverEmailAnnouncement,
		notifyOutboxPublishBatch.HandlerName().String():         notifyOutboxPublishBatch,
		schedulerRefreshDelayedSchedules.HandlerName().String(): schedulerRefreshDelayedSchedules,
	}
}
