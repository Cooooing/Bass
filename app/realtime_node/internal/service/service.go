package service

import (
	commonserver "common/pkg/server"
)

func ProvideServices(realtime *RealtimeService) []commonserver.Service {
	return []commonserver.Service{realtime}
}
