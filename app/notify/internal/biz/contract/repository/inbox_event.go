package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"
	"time"

	"notify/internal/biz/model"
)

type InboxEventRepo interface {
	SaveProcessing(ctx context.Context, req *InboxEventSaveProcessingReq) (*InboxEventSaveProcessingResp, error)
	Get(ctx context.Context, req *InboxEventReq) (*model.InboxEvent, error)
	List(ctx context.Context, req *InboxEventReq) ([]*model.InboxEvent, error)
	Map(ctx context.Context, req *InboxEventReq) (map[int64]*model.InboxEvent, error)
	Count(ctx context.Context, req *InboxEventReq) (int, error)
	Page(ctx context.Context, req *InboxEventReq, page *commonmodel.PageReq) (*InboxEventPageResp, error)
	Exist(ctx context.Context, req *InboxEventReq) (bool, error)
	ClaimRetry(ctx context.Context, req *InboxEventClaimRetryReq) (bool, error)
	MarkProcessed(ctx context.Context, req *InboxEventMarkProcessedReq) (bool, error)
	MarkFailed(ctx context.Context, req *InboxEventMarkFailedReq) (bool, error)
	MarkDead(ctx context.Context, req *InboxEventMarkDeadReq) (bool, error)
}

type InboxEventSaveProcessingReq struct {
	EventID                string
	BusinessIdempotencyKey string
	Subject                commonenum.EventSubject
	Payload                string
	Now                    time.Time
}

type InboxEventSaveProcessingResp struct {
	Event     *model.InboxEvent
	Claimed   bool
	Duplicate bool
}

type InboxEventPageResp struct {
	Rows []*model.InboxEvent
	Page *commonmodel.PageResp
}

type InboxEventClaimRetryReq struct {
	EventID           string
	Now               time.Time
	ProcessingTimeout time.Duration
	MaxRetry          int32
}

type InboxEventMarkProcessedReq struct {
	EventID      string
	AttemptCount int32
	Now          time.Time
}

type InboxEventMarkFailedReq struct {
	EventID      string
	AttemptCount int32
	LastError    string
	MaxRetry     int32
}

type InboxEventMarkDeadReq struct {
	EventID      string
	AttemptCount int32
	LastError    string
}

type InboxEventReq struct {
	Page     *commonmodel.PageReq
	ID       *int64
	IDs      []int64
	EventID  *string
	EventIDs []string
	Subject  *commonenum.EventSubject
	Status   *commonenum.InboxEventStatus
}
