package service

import (
	"common/pkg/server"
)

func ProvideServices(commonSystemService *CommonSystemService, privateChatService *PrivateChatService, globalChatService *GlobalChatService, statisticsService *StatisticsService, tccGlobalChatTopicService *TCCGlobalChatTopicService, globalChatBarrageService *GlobalChatBarrageService, tccGlobalChatBarrageService *TCCGlobalChatBarrageService, emojiService *EmojiService) []server.Service {
	return []server.Service{
		commonSystemService,
		privateChatService,
		globalChatService,
		statisticsService,
		tccGlobalChatTopicService,
		globalChatBarrageService,
		tccGlobalChatBarrageService,
		emojiService,
	}
}
