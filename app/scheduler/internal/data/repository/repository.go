package repository

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewDelayedTaskExecutionRecordRepo,
	NewDelayedTaskRepo,
	NewDelayedTaskVersionRepo,
	NewScheduledTaskExecutionRecordRepo,
	NewScheduledTaskRepo,
	NewScheduledTaskVersionRepo,
)
