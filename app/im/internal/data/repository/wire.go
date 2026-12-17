package repository

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewEmojiGroupRepo,
	NewGlobalChatBarrageRepo,
	NewGlobalChatMessageRepo,
	NewGlobalChatMuteRepo,
	NewGlobalChatTopicRepo,
	NewPrivateChatMessageRepo,
	NewPrivateChatSessionRepo,
	NewStatisticsRepo,
)
