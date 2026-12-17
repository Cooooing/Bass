package usecase

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewConsumerUsecase,
	NewDelayedTaskScheduleCoordinator,
	NewDelayedTaskUsecase,
	NewEventUsecase,
	NewScheduledTaskUsecase,
	NewTaskExecutionPolicy,
)
