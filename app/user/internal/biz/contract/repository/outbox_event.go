package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	commonevent "common/proto/gen/common/enums/event/v1"
	"context"
	"time"

	"user/internal/biz/model"
)

// OutboxEventSave defines an outbox event to persist.
type OutboxEventSave struct {
	Event *commonevent.Event
}

type OutboxEventRepo interface {
	Save(ctx context.Context, req *OutboxEventSave) (*model.OutboxEvent, error)
	Get(ctx context.Context, req *OutboxEventGetReq) (*model.OutboxEvent, error)
	List(ctx context.Context, req *OutboxEventGetReq) ([]*model.OutboxEvent, error)
	Map(ctx context.Context, req *OutboxEventGetReq) (map[int64]*model.OutboxEvent, error)
	Count(ctx context.Context, req *OutboxEventGetReq) (int, error)
	Exist(ctx context.Context, req *OutboxEventGetReq) (bool, error)
	Page(ctx context.Context, req *OutboxEventGetReq, page *commonmodel.PageReq) (*OutboxEventPageResp, error)
	ClaimOneForPublish(ctx context.Context, req *OutboxEventClaimOneForPublishReq) (*model.OutboxEvent, error)
	ClaimForPublish(ctx context.Context, req *OutboxEventClaimForPublishReq) ([]*model.OutboxEvent, error)
	MarkPublished(ctx context.Context, req *OutboxEventMarkPublishedReq) error
	MarkFailed(ctx context.Context, req *OutboxEventMarkFailedReq) error
}

type OutboxEventGetReq struct {
	ID       *int64
	IDs      []int64
	EventID  *string
	EventIDs []string
	Subject  *commonevent.EventSubject
	Status   *commonenum.OutboxEventStatus
}

type OutboxEventPageResp struct {
	Rows []*model.OutboxEvent
	Page commonmodel.PageResp
}

type OutboxEventClaimOneForPublishReq struct {
	ID          int64
	StaleBefore *time.Time
}

type OutboxEventClaimForPublishReq struct {
	Limit       int
	StaleBefore *time.Time
}

type OutboxEventMarkPublishedReq struct {
	ID          int64
	PublishedAt *time.Time
}

type OutboxEventMarkFailedReq struct {
	ID        int64
	LastError string
	MaxRetry  int32
}
