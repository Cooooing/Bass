package biz

import (
	"user/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.ProviderSet,
)
