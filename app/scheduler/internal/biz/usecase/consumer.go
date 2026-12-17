package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	commonenum "common/pkg/enum"

	contractevent "scheduler/internal/biz/contract/event"
	contractrepository "scheduler/internal/biz/contract/repository"
	"scheduler/internal/biz/model"
	"scheduler/internal/config"
	schedulerenum "scheduler/internal/enum"
)

type ConsumerUsecase struct {
	log            *slog.Logger
	conf           *config.Bootstrap
	inboxEventRepo contractrepository.InboxEventRepo
	eventUsecase   *EventUsecase
	eventRepo      contractevent.ConsumerRepo
}

func NewConsumerUsecase(
	logger *slog.Logger,
	conf *config.Bootstrap,
	inboxEventRepo contractrepository.InboxEventRepo,
	eventUsecase *EventUsecase,
	eventRepo contractevent.ConsumerRepo,
) *ConsumerUsecase {
	return &ConsumerUsecase{
		log:            logger,
		conf:           conf,
		inboxEventRepo: inboxEventRepo,
		eventUsecase:   eventUsecase,
		eventRepo:      eventRepo,
	}
}

func (u *ConsumerUsecase) Start(ctx context.Context) error {
	return u.eventRepo.Consume(ctx, u.eventUsecase.ConsumerGroups(ctx), u.Handle)
}

func (u *ConsumerUsecase) Stop(ctx context.Context) error {
	return u.eventRepo.Stop(ctx)
}

func (u *ConsumerUsecase) Handle(ctx context.Context, message *model.Event) (*contractevent.MessageHandleResult, error) {
	if message == nil || message.EventID == "" {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
	}
	now := time.Now()
	maxRetry := int32(3)
	if u.conf != nil && u.conf.GetEvent() != nil && u.conf.GetEvent().GetInbox() != nil && u.conf.GetEvent().GetInbox().GetMaxRetry() > 0 {
		maxRetry = u.conf.GetEvent().GetInbox().GetMaxRetry()
	}
	processingTimeout := time.Minute
	if u.conf != nil && u.conf.GetEvent() != nil && u.conf.GetEvent().GetInbox() != nil && u.conf.GetEvent().GetInbox().GetProcessingTimeout() != nil && u.conf.GetEvent().GetInbox().GetProcessingTimeout().AsDuration() > 0 {
		processingTimeout = u.conf.GetEvent().GetInbox().GetProcessingTimeout().AsDuration()
	}
	claimed, attemptCount, result, err := u.claimEvent(ctx, message, now, maxRetry, processingTimeout)
	if err != nil || !claimed {
		return result, err
	}
	handlerCtx, cancel := context.WithTimeout(ctx, processingTimeout)
	defer cancel()
	dispatchErr := u.eventUsecase.Dispatch(handlerCtx, message)
	if dispatchErr == nil {
		dispatchErr = handlerCtx.Err()
	}
	if dispatchErr != nil {
		return u.handleFailure(ctx, message, attemptCount, maxRetry, dispatchErr)
	}
	processed, err := u.inboxEventRepo.MarkProcessed(context.WithoutCancel(ctx), &contractrepository.InboxEventMarkProcessedReq{
		EventID: message.EventID, AttemptCount: attemptCount, Now: now,
	})
	if err != nil {
		return nil, err
	}
	if !processed {
		return u.retryOrDiscard(ctx, message.EventID)
	}
	return nil, nil
}

func (u *ConsumerUsecase) claimEvent(
	ctx context.Context,
	message *model.Event,
	now time.Time,
	maxRetry int32,
	processingTimeout time.Duration,
) (bool, int32, *contractevent.MessageHandleResult, error) {
	saved, err := u.inboxEventRepo.SaveProcessing(ctx, &contractrepository.InboxEventSaveProcessingReq{
		EventID: message.EventID, BusinessIdempotencyKey: message.BusinessIdempotencyKey,
		Subject: message.Subject, Payload: message.RawPayload, Now: now,
	})
	if err != nil {
		return false, 0, nil, err
	}
	if saved.Duplicate {
		return false, 0, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
	}
	if saved.Event != nil && (saved.Event.Status == commonenum.InboxEventStatusProcessed || saved.Event.Status == commonenum.InboxEventStatusDead) {
		return false, 0, nil, nil
	}
	if saved.Claimed {
		return true, saved.Event.AttemptCount, nil, nil
	}
	claimedRetry, err := u.inboxEventRepo.ClaimRetry(ctx, &contractrepository.InboxEventClaimRetryReq{
		EventID:           message.EventID,
		Now:               now,
		ProcessingTimeout: processingTimeout,
		MaxRetry:          maxRetry,
	})
	if err != nil {
		return false, 0, nil, err
	}
	if claimedRetry {
		current, err := u.inboxEventRepo.Get(ctx, &contractrepository.InboxEventReq{EventID: &message.EventID})
		if err != nil {
			return false, 0, nil, err
		}
		if current == nil {
			return false, 0, nil, errors.New("claimed inbox event was not found")
		}
		return true, current.AttemptCount, nil, nil
	}
	eventID := message.EventID
	current, err := u.inboxEventRepo.Get(ctx, &contractrepository.InboxEventReq{EventID: &eventID})
	if err != nil {
		return false, 0, nil, err
	}
	if current != nil && current.Status == commonenum.InboxEventStatusDead {
		return false, 0, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
	}
	return false, 0, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry}, nil
}

func (u *ConsumerUsecase) handleFailure(
	ctx context.Context,
	message *model.Event,
	attemptCount int32,
	maxRetry int32,
	dispatchErr error,
) (*contractevent.MessageHandleResult, error) {
	eventID := message.EventID
	if errors.Is(dispatchErr, errEventHandlerNotFound) {
		marked, err := u.inboxEventRepo.MarkDead(context.WithoutCancel(ctx), &contractrepository.InboxEventMarkDeadReq{
			EventID: eventID, AttemptCount: attemptCount, LastError: dispatchErr.Error(),
		})
		if err != nil {
			return nil, err
		}
		if !marked {
			return u.retryOrDiscard(ctx, eventID)
		}
		if u.log != nil {
			u.log.WarnContext(ctx, "event handler not found", "event_id", eventID, "subject", message.Subject)
		}
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
	}
	marked, markErr := u.inboxEventRepo.MarkFailed(context.WithoutCancel(ctx), &contractrepository.InboxEventMarkFailedReq{
		EventID: eventID, AttemptCount: attemptCount, LastError: dispatchErr.Error(), MaxRetry: maxRetry,
	})
	if u.log != nil {
		u.log.ErrorContext(ctx, "event handler failed", "event_id", eventID, "subject", message.Subject, "error", dispatchErr, "mark_error", markErr)
	}
	if markErr != nil {
		return nil, markErr
	}
	if !marked {
		return u.retryOrDiscard(ctx, eventID)
	}
	return u.retryOrDiscard(ctx, eventID)
}

func (u *ConsumerUsecase) retryOrDiscard(ctx context.Context, eventID string) (*contractevent.MessageHandleResult, error) {
	current, err := u.inboxEventRepo.Get(ctx, &contractrepository.InboxEventReq{EventID: &eventID})
	if err != nil {
		return nil, err
	}
	if current != nil && (current.Status == commonenum.InboxEventStatusDead || current.Status == commonenum.InboxEventStatusProcessed) {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
	}
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry}, nil
}
