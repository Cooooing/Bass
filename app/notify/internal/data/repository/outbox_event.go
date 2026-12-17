package repository

import (
	"context"
	"errors"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	commonevent "common/proto/gen/common/enums/event/v1"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/outboxevent"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ contractrepository.OutboxEventRepo = (*OutboxEventRepo)(nil)

type OutboxEventRepo struct {
	db *gen.Client
}

func NewOutboxEventRepo(db *gen.Client) contractrepository.OutboxEventRepo {
	return &OutboxEventRepo{db: db}
}

func (r *OutboxEventRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *OutboxEventRepo) SaveBatch(ctx context.Context, events []*commonevent.Event) error {
	if len(events) == 0 {
		return nil
	}
	client := r.getClient(ctx)
	headers := make(map[string]string)
	cel := propagation.MapCarrier(headers)
	otel.GetTextMapPropagator().Inject(ctx, cel)
	builders := make([]*gen.OutboxEventCreate, 0, len(events))
	for _, item := range events {
		if item == nil {
			return errors.New("outbox event is required")
		}
		subject, ok := commonenum.EventSubjectMap.ToEnum(item.GetSubject())
		if !ok {
			return errors.New("outbox event subject is invalid")
		}
		if item.GetEventId() == "" {
			item.EventId = uuid.NewString()
		}
		if item.GetTimestamp() == nil {
			item.Timestamp = timestamppb.Now()
		}
		payload, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(item)
		if err != nil {
			return err
		}
		create := client.OutboxEvent.Create().SetEventID(item.GetEventId()).SetSubject(subject.String()).SetPayload(string(payload))
		if len(headers) > 0 {
			create.SetHeaders(headers)
		}
		builders = append(builders, create)
	}
	return client.OutboxEvent.CreateBulk(builders...).OnConflict().DoNothing().Exec(ctx)
}

func (r *OutboxEventRepo) Get(ctx context.Context, req *contractrepository.OutboxEventGetReq) (*model.OutboxEvent, error) {
	row, err := r.getQuery(r.getClient(ctx).OutboxEvent.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *OutboxEventRepo) List(ctx context.Context, req *contractrepository.OutboxEventGetReq) ([]*model.OutboxEvent, error) {
	query := r.getQuery(r.getClient(ctx).OutboxEvent.Query(), req)
	if req != nil && req.Limit > 0 {
		query = query.Order(outboxevent.ByID()).Limit(req.Limit)
	}
	rows, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.OutboxEvent, _ int) *model.OutboxEvent { return r.toModel(row) }), nil
}

func (r *OutboxEventRepo) Map(ctx context.Context, req *contractrepository.OutboxEventGetReq) (map[int64]*model.OutboxEvent, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.OutboxEvent) (int64, *model.OutboxEvent) { return row.ID, row }), nil
}

func (r *OutboxEventRepo) Count(ctx context.Context, req *contractrepository.OutboxEventGetReq) (int, error) {
	return r.getQuery(r.getClient(ctx).OutboxEvent.Query(), req).Count(ctx)
}

func (r *OutboxEventRepo) Exist(ctx context.Context, req *contractrepository.OutboxEventGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).OutboxEvent.Query(), req).Exist(ctx)
}

func (r *OutboxEventRepo) Page(ctx context.Context, req *contractrepository.OutboxEventGetReq, page *commonmodel.PageReq) (*contractrepository.OutboxEventPageResp, error) {
	page = commonmodel.NormalizePage(page)
	query := r.getQuery(r.getClient(ctx).OutboxEvent.Query(), req)
	total, err := query.Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Asc(outboxevent.FieldID)).Offset(page.Offset()).Limit(page.Limit()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.OutboxEventPageResp{
		Rows: lo.Map(rows, func(row *gen.OutboxEvent, _ int) *model.OutboxEvent { return r.toModel(row) }),
		Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size},
	}, nil
}

func (r *OutboxEventRepo) ClaimOneForPublish(ctx context.Context, req *contractrepository.OutboxEventClaimOneForPublishReq) (*model.OutboxEvent, error) {
	if req == nil || req.ID == 0 || req.StaleBefore == nil {
		return nil, errors.New("outbox event id and stale_before are required")
	}
	client := r.getClient(ctx)
	row, err := client.OutboxEvent.Query().Where(
		outboxevent.ID(req.ID),
		outboxevent.Or(
			outboxevent.StatusIn(outboxevent.Status(commonenum.OutboxEventStatusPending), outboxevent.Status(commonenum.OutboxEventStatusFailed)),
			outboxevent.And(outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)), outboxevent.UpdatedAtLT(*req.StaleBefore)),
		),
		func(s *sql.Selector) { s.ForUpdate(sql.WithLockAction(sql.SkipLocked)) },
	).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row, err = client.OutboxEvent.UpdateOneID(row.ID).SetStatus(outboxevent.Status(commonenum.OutboxEventStatusPublishing)).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *OutboxEventRepo) MarkPublished(ctx context.Context, req *contractrepository.OutboxEventMarkPublishedReq) error {
	if req == nil || req.PublishedAt == nil {
		return errors.New("outbox event published_at is required")
	}
	update := r.getClient(ctx).OutboxEvent.Update().Where(
		outboxevent.ID(req.ID),
		outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)),
	)
	if req.ClaimedUpdatedAt != nil {
		update = update.Where(outboxevent.UpdatedAtEQ(*req.ClaimedUpdatedAt))
	}
	_, err := update.
		SetStatus(outboxevent.Status(commonenum.OutboxEventStatusPublished)).
		SetPublishedAt(*req.PublishedAt).ClearLastError().Save(ctx)
	return err
}

func (r *OutboxEventRepo) MarkFailed(ctx context.Context, req *contractrepository.OutboxEventMarkFailedReq) error {
	if req == nil {
		return errors.New("outbox event mark failed request is required")
	}
	row, err := r.getClient(ctx).OutboxEvent.Get(ctx, req.ID)
	if err != nil {
		return err
	}
	maxRetry := req.MaxRetry
	lastError := req.LastError
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	retryCount := row.RetryCount + 1
	status := commonenum.OutboxEventStatusFailed
	if maxRetry > 0 && retryCount >= maxRetry {
		status = commonenum.OutboxEventStatusDead
	}
	update := r.getClient(ctx).OutboxEvent.Update().Where(
		outboxevent.ID(req.ID),
		outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)),
	)
	if req.ClaimedUpdatedAt != nil {
		update = update.Where(outboxevent.UpdatedAtEQ(*req.ClaimedUpdatedAt))
	}
	_, err = update.SetStatus(outboxevent.Status(status)).SetRetryCount(retryCount).SetLastError(lastError).Save(ctx)
	return err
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
		query = query.Where(outboxevent.SubjectEQ(req.Subject.String()))
	}
	if req.Status != nil {
		query = query.Where(outboxevent.StatusEQ(outboxevent.Status(*req.Status)))
	}
	if req.ReadyForPublish {
		if req.StaleBefore == nil {
			return query.Where(outboxevent.ID(0))
		}
		query = query.Where(outboxevent.Or(
			outboxevent.StatusIn(outboxevent.Status(commonenum.OutboxEventStatusPending), outboxevent.Status(commonenum.OutboxEventStatusFailed)),
			outboxevent.And(outboxevent.StatusEQ(outboxevent.Status(commonenum.OutboxEventStatusPublishing)), outboxevent.UpdatedAtLT(*req.StaleBefore)),
		))
	}
	return query
}

func (r *OutboxEventRepo) toModel(row *gen.OutboxEvent) *model.OutboxEvent {
	return &model.OutboxEvent{
		ID: row.ID, EventID: row.EventID, Subject: commonenum.EventSubject(row.Subject), Payload: row.Payload,
		Headers: row.Headers, Status: commonenum.OutboxEventStatus(row.Status), RetryCount: row.RetryCount,
		LastError: row.LastError, UpdatedAt: row.UpdatedAt,
	}
}
