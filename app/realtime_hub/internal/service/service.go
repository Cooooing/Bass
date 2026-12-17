package service

import (
	"common/pkg/server"
)

func ProvideServices(system *CommonSystemService, realtime *RealtimeService) []server.Service {
	return []server.Service{system, realtime}
}
