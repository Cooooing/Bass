package biz

import (
	commonclient "common/pkg/client"
	"log/slog"

	"scheduler/internal/biz/usecase"
	"scheduler/internal/biz/usecase/handler"
	"scheduler/internal/biz/usecase/task"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	ProvideSchedulerWorkerPool,
	handler.ProviderSet,
	task.ProviderSet,
	usecase.ProviderSet,
)

func ProvideSchedulerWorkerPool(logger *slog.Logger) (*commonclient.WorkerPool, func(), error) {
	return commonclient.NewWorkerPool(logger, nil)
}
