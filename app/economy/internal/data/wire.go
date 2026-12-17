package data

import (
	commonClient "common/pkg/client"

	"economy/internal/data/client"
	"economy/internal/data/repository"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	ProvideConsul,
	commonClient.ConsulProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	ProvideTCCBranchExecutor,
	ProvideDTMConfig,
	commonClient.DTMProviderSet,
	repository.ProviderSet,
)
