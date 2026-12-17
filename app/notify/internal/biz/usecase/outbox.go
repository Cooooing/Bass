package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"common/pkg/constant"
	utilent "common/pkg/util/ent"
	event "common/proto/gen/common/enums/event/v1"

	contractevent "notify/internal/biz/contract/event"
	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
)

type OutboxUsecase struct {
	logger         *slog.Logger
	tx             utilent.TxFunc
	outboxRepo     contractrepository.OutboxEventRepo
	eventClient    contractevent.EventClient
	defaultLimit   int
	defaultTimeout time.Duration
}

func NewOutboxUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	outboxRepo contractrepository.OutboxEventRepo,
	eventClient contractevent.EventClient,
) *OutboxUsecase {
	return &OutboxUsecase{
		logger: logger, tx: tx, outboxRepo: outboxRepo, eventClient: eventClient,
		defaultLimit: 1000, defaultTimeout: time.Minute,
	}
}

func (u *OutboxUsecase) EnsureEventStream(ctx context.Context) error {
	return u.eventClient.Ensure(ctx)
}

type PublishOutboxEventsReq struct {
	Limit          int
	PublishTimeout time.Duration
	MaxRetry       int32
	EventIDs       []string
}

type PublishOutboxEventsResp struct {
	Claimed   int32
	Published int32
	Failed    int32
	Skipped   int32
}

func (u *OutboxUsecase) Enqueue(ctx context.Context, events []*event.Event) error {
	return u.outboxRepo.SaveBatch(ctx, events)
}

func (u *OutboxUsecase) PublishByEventID(ctx context.Context, eventID string) (*PublishOutboxEventResp, error) {
	if eventID == "" {
		return nil, errors.New("outbox event ID is required")
	}
	item, err := u.outboxRepo.Get(ctx, &contractrepository.OutboxEventGetReq{EventID: &eventID})
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fmt.Errorf("outbox event %q was not found", eventID)
	}
	return u.Publish(ctx, &PublishOutboxEventReq{ID: item.ID})
}

type PublishOutboxEventReq struct {
	ID             int64
	PublishTimeout time.Duration
	MaxRetry       int32
}

type PublishOutboxEventResp struct {
	Published bool
	Skipped   bool
}

func (u *OutboxUsecase) Publish(ctx context.Context, req *PublishOutboxEventReq) (*PublishOutboxEventResp, error) {
	if req == nil || req.ID <= 0 {
		return nil, errors.New("outbox event ID is required")
	}
	publishTimeout, maxRetry := u.defaultTimeout, int32(0)
	if req.PublishTimeout > 0 {
		publishTimeout = req.PublishTimeout
	}
	if req.MaxRetry > 0 {
		maxRetry = req.MaxRetry
	}
	var item *model.OutboxEvent
	err := u.tx(ctx, func(ctx context.Context) error {
		var err error
		item, err = u.outboxRepo.ClaimOneForPublish(ctx, &contractrepository.OutboxEventClaimOneForPublishReq{
			ID: req.ID, StaleBefore: new(time.Now().Add(-publishTimeout)),
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	if item == nil {
		return &PublishOutboxEventResp{Skipped: true}, nil
	}
	published, err := u.publishClaimedEvent(ctx, item, maxRetry)
	if err != nil {
		return nil, err
	}
	return &PublishOutboxEventResp{Published: published}, nil
}

func (u *OutboxUsecase) PublishBatch(ctx context.Context, req *PublishOutboxEventsReq) (*PublishOutboxEventsResp, error) {
	limit, publishTimeout, maxRetry := u.defaultLimit, u.defaultTimeout, int32(0)
	if req != nil && req.Limit > 0 {
		limit = req.Limit
	}
	if req != nil && req.PublishTimeout > 0 {
		publishTimeout = req.PublishTimeout
	}
	if req != nil && req.MaxRetry > 0 {
		maxRetry = req.MaxRetry
	}
	var eventIDs []string
	if req != nil {
		eventIDs = req.EventIDs
	}
	var events []*model.OutboxEvent
	var err error
	if len(eventIDs) > 0 {
		events, err = u.outboxRepo.List(ctx, &contractrepository.OutboxEventGetReq{EventIDs: eventIDs})
	} else {
		events, err = u.outboxRepo.List(ctx, &contractrepository.OutboxEventGetReq{
			ReadyForPublish: true, StaleBefore: new(time.Now().Add(-publishTimeout)), Limit: limit,
		})
	}
	if err != nil {
		return nil, err
	}
	resp := &PublishOutboxEventsResp{}
	for _, candidate := range events {
		if candidate == nil {
			resp.Skipped++
			continue
		}
		result, publishErr := u.Publish(ctx, &PublishOutboxEventReq{
			ID: candidate.ID, PublishTimeout: publishTimeout, MaxRetry: maxRetry,
		})
		switch {
		case publishErr != nil:
			resp.Claimed++
			resp.Failed++
			if u.logger != nil {
				u.logger.ErrorContext(ctx, "publish notify outbox event failed", constant.LogFieldEventID, candidate.EventID, constant.LogFieldErr, publishErr)
			}
		case result.Skipped:
			resp.Skipped++
		case result.Published:
			resp.Claimed++
			resp.Published++
		default:
			resp.Claimed++
			resp.Failed++
		}
		if ctx.Err() != nil {
			return resp, ctx.Err()
		}
	}
	return resp, nil
}

func (u *OutboxUsecase) publishClaimedEvent(ctx context.Context, item *model.OutboxEvent, maxRetry int32) (bool, error) {
	err := u.eventClient.Publish(ctx, &contractevent.EventClientMessage{
		EventID: item.EventID, Subject: item.Subject.String(), Payload: item.Payload, Headers: item.Headers,
	})
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if markErr := u.outboxRepo.MarkFailed(ctx, &contractrepository.OutboxEventMarkFailedReq{
			ID: item.ID, ClaimedUpdatedAt: item.UpdatedAt, LastError: err.Error(), MaxRetry: maxRetry,
		}); markErr != nil {
			return false, markErr
		}
		return false, nil
	}
	if err := u.outboxRepo.MarkPublished(ctx, &contractrepository.OutboxEventMarkPublishedReq{
		ID: item.ID, ClaimedUpdatedAt: item.UpdatedAt, PublishedAt: new(time.Now()),
	}); err != nil {
		return false, err
	}
	return true, nil
}
