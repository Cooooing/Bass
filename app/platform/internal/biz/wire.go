package biz

import (
	"platform/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.ProviderSet,
)
