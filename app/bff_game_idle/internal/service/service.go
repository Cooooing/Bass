package service

import (
	"common/pkg/server"
)

func ProvideServices(
	commonSystemService *CommonSystemService,
	authService *AuthService,
	characterService *CharacterService,
	webSocketService *WebSocketService,
	webSocketTicketService *WebSocketTicketService,
) []server.Service {
	return []server.Service{
		commonSystemService,
		authService,
		characterService,
		webSocketService,
		webSocketTicketService,
	}
}
