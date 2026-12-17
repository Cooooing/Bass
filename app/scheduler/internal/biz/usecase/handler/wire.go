package handler

import (
	commonenum "common/pkg/enum"

	"scheduler/internal/biz/usecase"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewNotificationEmailAnnouncementHandler,
	NewNotificationStationAnnouncementHandler,
	ProvideEventHandlers,
)

func ProvideEventHandlers(
	stationAnnouncement *NotificationStationAnnouncementHandler,
	emailAnnouncement *NotificationEmailAnnouncementHandler,
) map[commonenum.EventSubject][]usecase.EventHandler {
	return map[commonenum.EventSubject][]usecase.EventHandler{
		commonenum.EventSubjectNotifyStationAnnouncementSchedule: {stationAnnouncement},
		commonenum.EventSubjectNotifyEmailAnnouncementSchedule:   {emailAnnouncement},
	}
}
