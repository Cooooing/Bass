package event

import (
	"context"

	commonenum "common/pkg/enum"

	"scheduler/internal/biz/model"
)

type ConsumerRepo interface {
	Consume(ctx context.Context, groups []*ConsumerGroup, handler func(context.Context, *model.Event) (*MessageHandleResult, error)) error
	Stop(ctx context.Context) error
}

type ConsumerGroup struct {
	Stream   commonenum.EventStream
	Durable  commonenum.EventConsumer
	Subjects []commonenum.EventSubject
}
