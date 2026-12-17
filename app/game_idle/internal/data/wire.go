package data

import (
	commonClient "common/pkg/client"
	nats "common/pkg/client/nats"
	"common/pkg/client/timewheel"

	"game_idle/internal/data/client"
	"game_idle/internal/data/event"
	"game_idle/internal/data/repository"

	"github.com/google/wire"
)

// DataProviderSet 提供微服务模式的数据层依赖。
var DataProviderSet = wire.NewSet(
	ModuleProviderSet,
	commonClient.ObservabilityProviderSet,
	nats.ProviderSet,
	ProvideConsul,
	commonClient.ConsulProviderSet,
)

// ModuleProviderSet 提供不依赖服务发现的模块数据层依赖。
var ModuleProviderSet = wire.NewSet(
	commonClient.SQLProviderSet,
	ProvideDatabase,
	client.ProviderSet,
	ProvideGenClient,
	timewheel.ProviderSet,
	ProvideNats,
	ProvideTimeWheel,
	repository.ProviderSet,
	ProvideCharacterStateRepo,
	event.ProviderSet,
)
