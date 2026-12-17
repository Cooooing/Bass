package model

import commonenum "common/pkg/enum"

type Event struct {
	EventID                string
	BusinessIdempotencyKey string
	Subject                commonenum.EventSubject
	RawPayload             string
}
