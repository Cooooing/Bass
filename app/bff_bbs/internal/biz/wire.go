package biz

import (
	"bff_bbs/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.ProviderSet,
)
