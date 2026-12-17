package repository

import (
	"context"
	"time"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	event "common/proto/gen/common/enums/event/v1"

	"notify/internal/biz/model"
)

type OutboxEventRepo interface {
	SaveBatch(ctx context.Context, events []*event.Event) error
	Get(ctx context.Context, req *OutboxEventGetReq) (*model.OutboxEvent, error)
	List(ctx context.Context, req *OutboxEventGetReq) ([]*model.OutboxEvent, error)
	Map(ctx context.Context, req *OutboxEventGetReq) (map[int64]*model.OutboxEvent, error)
	Count(ctx context.Context, req *OutboxEventGetReq) (int, error)
	Exist(ctx context.Context, req *OutboxEventGetReq) (bool, error)
	Page(ctx context.Context, req *OutboxEventGetReq, page *commonmodel.PageReq) (*OutboxEventPageResp, error)
	ClaimOneForPublish(ctx context.Context, req *OutboxEventClaimOneForPublishReq) (*model.OutboxEvent, error)
	MarkPublished(ctx context.Context, req *OutboxEventMarkPublishedReq) error
	MarkFailed(ctx context.Context, req *OutboxEventMarkFailedReq) error
}

type OutboxEventGetReq struct {
	ID              *int64
	IDs             []int64
	EventID         *string
	EventIDs        []string
	Subject         *commonenum.EventSubject
	Status          *commonenum.OutboxEventStatus
	ReadyForPublish bool
	StaleBefore     *time.Time
	Limit           int
}

type OutboxEventPageResp struct {
	Rows []*model.OutboxEvent
	Page *commonmodel.PageResp
}

type OutboxEventClaimOneForPublishReq struct {
	ID          int64
	StaleBefore *time.Time
}

type OutboxEventMarkPublishedReq struct {
	ID               int64
	ClaimedUpdatedAt *time.Time
	PublishedAt      *time.Time
}

type OutboxEventMarkFailedReq struct {
	ID               int64
	ClaimedUpdatedAt *time.Time
	LastError        string
	MaxRetry         int32
}
