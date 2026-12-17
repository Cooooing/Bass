package biz

import (
	"economy/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.ProviderSet,
)
