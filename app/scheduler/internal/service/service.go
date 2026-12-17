package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	schedulerScheduledTaskService *SchedulerScheduledTaskService,
	schedulerDelayedTaskService *SchedulerDelayedTaskService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		schedulerScheduledTaskService,
		schedulerDelayedTaskService,
	}
}
