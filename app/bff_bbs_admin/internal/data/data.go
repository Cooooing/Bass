package data

import (
	commonclient "common/pkg/client"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/config"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的基础设施依赖。
var DataProviderSet = wire.NewSet(
	commonclient.NewObservability,
	ProvideConsul,
	commonclient.NewConsulClient,
)

func ProvideConsul(c *config.Bootstrap) *commonv1.Consul {
	return c.GetConsul()
}
