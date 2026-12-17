package biz

import (
	commonclient "common/pkg/client"
	"log/slog"

	"notify/internal/biz/usecase"
	"notify/internal/biz/usecase/channel"
	"notify/internal/biz/usecase/handler"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	ProvideNotifyWorkerPool,
	channel.ProviderSet,
	handler.ProviderSet,
	usecase.ProviderSet,
)

func ProvideNotifyWorkerPool(logger *slog.Logger) (*commonclient.WorkerPool, func(), error) {
	return commonclient.NewWorkerPool(logger, nil)
}
