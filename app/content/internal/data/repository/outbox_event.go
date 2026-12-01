package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	commonevent "common/proto/gen/common/enums/event/v1"
	"context"
	"errors"
	"fmt"

	contractrepository "content/internal/biz/contract/repository"

	"content/internal/data/gen"
	"content/internal/data/gen/outboxevent"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ contractrepository.OutboxEventRepo = (*OutboxEventRepo)(nil)

type OutboxEventRepo struct {
	db *gen.Client
}

func NewOutboxEventRepo(
	db *gen.Client,
) contractrepository.OutboxEventRepo {
	return &OutboxEventRepo{
		db: db,
	}
}

func (r *OutboxEventRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *OutboxEventRepo) Save(ctx context.Context, event *commonevent.Event) (*contractrepository.OutboxEvent, error) {
	if event == nil {
		return nil, fmt.Errorf("outbox event is nil")
	}
	subject, ok := commonenum.EventSubjectMap.ToEnum(event.GetSubject())
	if !ok {
		return nil, fmt.Errorf("unknown event subject: %s", event.GetSubject())
	}
	if event.GetEventId() == "" {
		event.EventId = uuid.NewString()
	}
	if event.GetTimestamp() == nil {
		event.Timestamp = timestamppb.Now()
	}
	payloadBytes, err := protojson.MarshalOptions{
		UseProtoNames: true,
	}.Marshal(event)
	if err != nil {
		return nil, err
	}
	payload := string(payloadBytes)
	headers := map[string]string{}
	otel.GetTextMapPropagator().Inject(ctx, propagation.MapCarrier(headers))

	create := r.getClient(ctx).OutboxEvent.Create().
		SetEventID(event.GetEventId()).
		SetSubject(subject.String()).
		SetPayload(payload)
	if len(headers) > 0 {
		create.SetHeaders(headers)
	}
	saved, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.OutboxEvent{
		ID:         saved.ID,
		EventID:    saved.EventID,
		Subject:    commonenum.EventSubject(saved.Subject),
		Payload:    saved.Payload,
		Headers:    saved.Headers,
		Status:     commonenum.OutboxEventStatus(saved.Status),
		RetryCount: saved.RetryCount,
		LastError:  saved.LastError,
		UpdatedAt:  saved.UpdatedAt,
	}, nil
}

func (r *OutboxEventRepo) Get(ctx context.Context, req *contractrepository.OutboxEventGetReq) (*contractrepository.OutboxEvent, error) {
	query := r.getClient(ctx).OutboxEvent.Query()
	query = r.getQuery(query, req)
	event, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &contractrepository.OutboxEvent{
		ID:         event.ID,
		EventID:    event.EventID,
		Subject:    commonenum.EventSubject(event.Subject),
		Payload:    event.Payload,
		Headers:    event.Headers,
		Status:     commonenum.OutboxEventStatus(event.Status),
		RetryCount: event.RetryCount,
		LastError:  event.LastError,
		UpdatedAt:  event.UpdatedAt,
	}, nil
}

func (r *OutboxEventRepo) List(ctx context.Context, req *contractrepository.OutboxEventGetReq) ([]*contractrepository.OutboxEvent, error) {
	query := r.getClient(ctx).OutboxEvent.Query()
	query = r.getQuery(query, req)
	events, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*contractrepository.OutboxEvent, 0, len(events))
	for _, event := range events {
		result = append(result, &contractrepository.OutboxEvent{
			ID:         event.ID,
			EventID:    event.EventID,
			Subject:    commonenum.EventSubject(event.Subject),
			Payload:    event.Payload,
			Headers:    event.Headers,
			Status:     commonenum.OutboxEventStatus(event.Status),
			RetryCount: event.RetryCount,
			LastError:  event.LastError,
			UpdatedAt:  event.UpdatedAt,
		})
	}
	return result, nil
}

func (r *OutboxEventRepo) Map(ctx context.Context, req *contractrepository.OutboxEventGetReq) (map[int64]*contractrepository.OutboxEvent, error) {
	listResp, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*contractrepository.OutboxEvent, len(listResp))
	for _, item := range listResp {
		result[item.ID] = item
	}
	return result, nil
}

func (r *OutboxEventRepo) Count(ctx context.Context, req *contractrepository.OutboxEventGetReq) (int, error) {
	query := r.getClient(ctx).OutboxEvent.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *OutboxEventRepo) Exist(ctx context.Context, req *contractrepository.OutboxEventGetReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *OutboxEventRepo) Page(ctx context.Context, req *contractrepository.OutboxEventGetReq, pageReq *commonmodel.PageReq) (*contractrepository.OutboxEventPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).OutboxEvent.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	events, err := query.
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*contractrepository.OutboxEvent, 0, len(events))
	for _, event := range events {
		result = append(result, &contractrepository.OutboxEvent{
			ID:         event.ID,
			EventID:    event.EventID,
			Subject:    commonenum.EventSubject(event.Subject),
			Payload:    event.Payload,
			Headers:    event.Headers,
			Status:     commonenum.OutboxEventStatus(event.Status),
			RetryCount: event.RetryCount,
			LastError:  event.LastError,
			UpdatedAt:  event.UpdatedAt,
		})
	}
	return &contractrepository.OutboxEventPageResp{
		Rows: result,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *OutboxEventRepo) ClaimOneForPublish(ctx context.Context, req *contractrepository.OutboxEventClaimOneForPublishReq) (*contractrepository.OutboxEvent, error) {
	if req == nil || req.ID == 0 || req.StaleBefore == nil {
		return nil, errors.New("outbox event id and stale_before are required")
	}
	c := r.getClient(ctx)
	event, err := c.OutboxEvent.Query().
		Where(
			outboxevent.ID(req.ID),
			outboxevent.Or(
				outboxevent.StatusIn(
					outboxevent.Status(commonenum.OutboxEventStatusPending),
					outboxevent.Status(commonenum.OutboxEventStatusFailed),
				),
				outboxevent.And(
					outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)),
					outboxevent.UpdatedAtLT(*req.StaleBefore),
				),
			),
			func(s *sql.Selector) {
				s.ForUpdate(sql.WithLockAction(sql.SkipLocked))
			},
		).
		Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err = c.OutboxEvent.Update().
		Where(outboxevent.ID(event.ID)).
		SetStatus(outboxevent.Status(commonenum.OutboxEventStatusPublishing)).
		Save(ctx); err != nil {
		return nil, err
	}
	return &contractrepository.OutboxEvent{
		ID:         event.ID,
		EventID:    event.EventID,
		Subject:    commonenum.EventSubject(event.Subject),
		Payload:    event.Payload,
		Headers:    event.Headers,
		Status:     commonenum.OutboxEventStatus(event.Status),
		RetryCount: event.RetryCount,
		LastError:  event.LastError,
		UpdatedAt:  event.UpdatedAt,
	}, nil
}

func (r *OutboxEventRepo) ClaimForPublish(ctx context.Context, req *contractrepository.OutboxEventClaimForPublishReq) ([]*contractrepository.OutboxEvent, error) {
	if req == nil || req.StaleBefore == nil {
		return nil, errors.New("outbox event stale_before is required")
	}
	c := r.getClient(ctx)
	events, err := c.OutboxEvent.Query().
		Where(
			outboxevent.Or(
				outboxevent.StatusIn(
					outboxevent.Status(commonenum.OutboxEventStatusPending),
					outboxevent.Status(commonenum.OutboxEventStatusFailed),
				),
				outboxevent.And(
					outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)),
					outboxevent.UpdatedAtLT(*req.StaleBefore),
				),
			),
			func(s *sql.Selector) {
				s.ForUpdate(sql.WithLockAction(sql.SkipLocked))
			},
		).
		Order(outboxevent.ByID()).
		Limit(req.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(events))
	claimed := make([]*contractrepository.OutboxEvent, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
		claimed = append(claimed, &contractrepository.OutboxEvent{
			ID:         event.ID,
			EventID:    event.EventID,
			Subject:    commonenum.EventSubject(event.Subject),
			Payload:    event.Payload,
			Headers:    event.Headers,
			Status:     commonenum.OutboxEventStatus(event.Status),
			RetryCount: event.RetryCount,
			LastError:  event.LastError,
			UpdatedAt:  event.UpdatedAt,
		})
	}
	if _, err = c.OutboxEvent.Update().
		Where(outboxevent.IDIn(ids...)).
		SetStatus(outboxevent.Status(commonenum.OutboxEventStatusPublishing)).
		Save(ctx); err != nil {
		return nil, err
	}
	return claimed, nil
}

func (r *OutboxEventRepo) MarkPublished(ctx context.Context, req *contractrepository.OutboxEventMarkPublishedReq) error {
	if req == nil || req.PublishedAt == nil {
		return errors.New("outbox event published_at is required")
	}
	return r.getClient(ctx).OutboxEvent.UpdateOneID(req.ID).
		SetStatus(outboxevent.Status(commonenum.OutboxEventStatusPublished)).
		SetPublishedAt(*req.PublishedAt).
		ClearLastError().
		Exec(ctx)
}

func (r *OutboxEventRepo) MarkFailed(ctx context.Context, req *contractrepository.OutboxEventMarkFailedReq) error {
	if req == nil {
		return errors.New("outbox event mark failed request is required")
	}
	lastError := req.LastError
	maxRetry := req.MaxRetry
	if maxRetry <= 0 {
		maxRetry = 1
	}
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	c := r.getClient(ctx)
	event, err := c.OutboxEvent.Get(ctx, req.ID)
	if err != nil {
		return err
	}
	retryCount := event.RetryCount + 1
	status := commonenum.OutboxEventStatusFailed
	if retryCount >= maxRetry {
		status = commonenum.OutboxEventStatusDead
	}
	return c.OutboxEvent.UpdateOneID(req.ID).
		SetStatus(outboxevent.Status(status)).
		SetRetryCount(retryCount).
		SetLastError(lastError).
		Exec(ctx)
}

func (r *OutboxEventRepo) getQuery(query *gen.OutboxEventQuery, req *contractrepository.OutboxEventGetReq) *gen.OutboxEventQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(outboxevent.ID(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(outboxevent.IDIn(req.IDs...))
	}
	if req.EventID != nil {
		query = query.Where(outboxevent.EventID(*req.EventID))
	}
	if len(req.EventIDs) > 0 {
		query = query.Where(outboxevent.EventIDIn(req.EventIDs...))
	}
	if req.Subject != nil {
		subject, ok := commonenum.EventSubjectMap.ToEnum(*req.Subject)
		if ok {
			query = query.Where(outboxevent.SubjectEQ(subject.String()))
		}
	}
	if req.Status != nil {
		query = query.Where(outboxevent.StatusEQ(outboxevent.Status(*req.Status)))
	}
	return query
}
