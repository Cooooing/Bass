package rpc

import (
	"github.com/google/wire"
)

// LocalProviderSet 提供模块化单体模式下的本地 RPC 客户端。
var LocalProviderSet = wire.NewSet(
	ProvideLocalUserClient,
	ProvideLocalContentClient,
	ProvideLocalEconomyClient,
	ProvideLocalIMClient,
	ProvideLocalNotifyClient,
	ProvideLocalPlatformClient,
	ProvideLocalRealtimeHubClient,
	ProvideLocalSchedulerClient,
	ProvideLocalGameIdleClient,
	ProvideLocalBadgeClient,
)

var RemoteProviderSet = wire.NewSet(
	ProvideUserClient,
	ProvideContentClient,
	ProvideEconomyClient,
	ProvideIMClient,
	ProvideNotifyClient,
	ProvidePlatformClient,
	ProvideRealtimeHubClient,
	ProvideSchedulerClient,
	ProvideGameIdleClient,
	ProvideBadgeClient,
)
