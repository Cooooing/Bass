package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewSchedulerScheduledTaskService,
	NewSchedulerDelayedTaskService,
)
