package service

import (
	"github.com/google/wire"
)

var ServiceProviderSet = wire.NewSet(
	ProvideServices,
	NewCommonSystemService,
	NewPrivateChatService,
	NewGlobalChatService,
	NewStatisticsService,
	NewTCCGlobalChatTopicService,
	NewGlobalChatBarrageService,
	NewTCCGlobalChatBarrageService,
	NewEmojiService,
)
