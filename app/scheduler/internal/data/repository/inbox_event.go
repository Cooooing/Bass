package repository

import (
	"context"
	"errors"
	"fmt"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	contractrepository "scheduler/internal/biz/contract/repository"
	"scheduler/internal/biz/model"
	"scheduler/internal/data/gen"
	"scheduler/internal/data/gen/inboxevent"
	"scheduler/internal/data/gen/predicate"

	"github.com/samber/lo"
)

var _ contractrepository.InboxEventRepo = (*InboxEventRepo)(nil)

type InboxEventRepo struct {
	db *gen.Client
}

func NewInboxEventRepo(db *gen.Client) contractrepository.InboxEventRepo {
	return &InboxEventRepo{db: db}
}

func (r *InboxEventRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *InboxEventRepo) SaveProcessing(ctx context.Context, req *contractrepository.InboxEventSaveProcessingReq) (*contractrepository.InboxEventSaveProcessingResp, error) {
	if req == nil || req.EventID == "" {
		return nil, errors.New("inbox event ID is required")
	}
	if _, ok := commonenum.EventSubjectMap.ToProto(req.Subject); !ok {
		return nil, fmt.Errorf("unknown event subject: %s", req.Subject)
	}
	client := r.getClient(ctx)
	create := client.InboxEvent.Create().
		SetEventID(req.EventID).
		SetSubject(req.Subject.String()).
		SetPayload(req.Payload).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusProcessing)).
		SetAttemptCount(1).
		SetProcessingStartedAt(req.Now)
	if req.BusinessIdempotencyKey != "" {
		create.SetBusinessIdempotencyKey(req.BusinessIdempotencyKey)
	}
	row, err := create.Save(ctx)
	if err == nil {
		return &contractrepository.InboxEventSaveProcessingResp{Event: r.toModel(row), Claimed: true}, nil
	}
	if !gen.IsConstraintError(err) {
		return nil, err
	}
	existing, err := client.InboxEvent.Query().Where(inboxevent.EventIDEQ(req.EventID)).Only(ctx)
	duplicate := false
	if gen.IsNotFound(err) && req.BusinessIdempotencyKey != "" {
		existing, err = client.InboxEvent.Query().
			Where(inboxevent.BusinessIdempotencyKeyEQ(req.BusinessIdempotencyKey)).
			Only(ctx)
		duplicate = err == nil
	}
	if err != nil {
		return nil, err
	}
	return &contractrepository.InboxEventSaveProcessingResp{Event: r.toModel(existing), Duplicate: duplicate}, nil
}

func (r *InboxEventRepo) Get(ctx context.Context, req *contractrepository.InboxEventReq) (*model.InboxEvent, error) {
	row, err := r.getQuery(r.getClient(ctx).InboxEvent.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *InboxEventRepo) List(ctx context.Context, req *contractrepository.InboxEventReq) ([]*model.InboxEvent, error) {
	rows, err := r.getQuery(r.getClient(ctx).InboxEvent.Query(), req).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.InboxEvent, _ int) *model.InboxEvent { return r.toModel(row) }), nil
}

func (r *InboxEventRepo) Map(ctx context.Context, req *contractrepository.InboxEventReq) (map[int64]*model.InboxEvent, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.InboxEvent) (int64, *model.InboxEvent) { return row.ID, row }), nil
}

func (r *InboxEventRepo) Count(ctx context.Context, req *contractrepository.InboxEventReq) (int, error) {
	return r.getQuery(r.getClient(ctx).InboxEvent.Query(), req).Count(ctx)
}

func (r *InboxEventRepo) Page(ctx context.Context, req *contractrepository.InboxEventReq, pageReq *commonmodel.PageReq) (*contractrepository.InboxEventPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).InboxEvent.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Asc(inboxevent.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.InboxEventPageResp{
		Rows: lo.Map(rows, func(row *gen.InboxEvent, _ int) *model.InboxEvent { return r.toModel(row) }),
		Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size},
	}, nil
}

func (r *InboxEventRepo) Exist(ctx context.Context, req *contractrepository.InboxEventReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).InboxEvent.Query(), req).Exist(ctx)
}

func (r *InboxEventRepo) ClaimRetry(ctx context.Context, req *contractrepository.InboxEventClaimRetryReq) (bool, error) {
	if req == nil || req.EventID == "" {
		return false, errors.New("inbox event ID is required")
	}
	conditions := []predicate.InboxEvent{
		inboxevent.Or(
			inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusReceived)),
			inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusFailed)),
			inboxevent.And(
				inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
				inboxevent.ProcessingStartedAtLTE(req.Now.Add(-req.ProcessingTimeout)),
			),
		),
	}
	if req.MaxRetry > 0 {
		conditions = append(conditions, inboxevent.AttemptCountLT(req.MaxRetry))
	}
	client := r.getClient(ctx)
	count, err := client.InboxEvent.Update().
		Where(append([]predicate.InboxEvent{inboxevent.EventIDEQ(req.EventID)}, conditions...)...).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusProcessing)).
		SetProcessingStartedAt(req.Now).
		AddAttemptCount(1).
		ClearLastError().ClearProcessedAt().Save(ctx)
	if err != nil || count > 0 || req.MaxRetry <= 0 {
		return count > 0, err
	}
	_, err = client.InboxEvent.Update().
		Where(inboxevent.EventIDEQ(req.EventID), inboxevent.AttemptCountGTE(req.MaxRetry), conditions[0]).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusDead)).Save(ctx)
	return false, err
}

func (r *InboxEventRepo) MarkProcessed(ctx context.Context, req *contractrepository.InboxEventMarkProcessedReq) (bool, error) {
	if req == nil {
		return false, errors.New("inbox event mark processed request is required")
	}
	if req.AttemptCount <= 0 {
		return false, errors.New("inbox event attempt count is required")
	}
	count, err := r.getClient(ctx).InboxEvent.Update().Where(
		inboxevent.EventIDEQ(req.EventID),
		inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
		inboxevent.AttemptCountEQ(req.AttemptCount),
	).SetStatus(inboxevent.Status(commonenum.InboxEventStatusProcessed)).SetProcessedAt(req.Now).ClearLastError().Save(ctx)
	return count > 0, err
}

func (r *InboxEventRepo) MarkFailed(ctx context.Context, req *contractrepository.InboxEventMarkFailedReq) (bool, error) {
	if req == nil {
		return false, errors.New("inbox event mark failed request is required")
	}
	if req.AttemptCount <= 0 {
		return false, errors.New("inbox event attempt count is required")
	}
	lastError := req.LastError
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	row, err := r.getClient(ctx).InboxEvent.Query().Where(
		inboxevent.EventIDEQ(req.EventID),
		inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
		inboxevent.AttemptCountEQ(req.AttemptCount),
	).Only(ctx)
	if gen.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	status := commonenum.InboxEventStatusFailed
	if req.MaxRetry > 0 && row.AttemptCount >= req.MaxRetry {
		status = commonenum.InboxEventStatusDead
	}
	count, err := r.getClient(ctx).InboxEvent.Update().Where(
		inboxevent.EventIDEQ(req.EventID),
		inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
		inboxevent.AttemptCountEQ(req.AttemptCount),
	).SetStatus(inboxevent.Status(status)).SetLastError(lastError).Save(ctx)
	return count > 0, err
}

func (r *InboxEventRepo) MarkDead(ctx context.Context, req *contractrepository.InboxEventMarkDeadReq) (bool, error) {
	if req == nil {
		return false, errors.New("inbox event mark dead request is required")
	}
	if req.AttemptCount <= 0 {
		return false, errors.New("inbox event attempt count is required")
	}
	lastError := req.LastError
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	count, err := r.getClient(ctx).InboxEvent.Update().Where(
		inboxevent.EventIDEQ(req.EventID),
		inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
		inboxevent.AttemptCountEQ(req.AttemptCount),
	).SetStatus(inboxevent.Status(commonenum.InboxEventStatusDead)).SetLastError(lastError).Save(ctx)
	return count > 0, err
}

func (r *InboxEventRepo) getQuery(query *gen.InboxEventQuery, req *contractrepository.InboxEventReq) *gen.InboxEventQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(inboxevent.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(inboxevent.IDIn(req.IDs...))
	}
	if req.EventID != nil {
		query = query.Where(inboxevent.EventIDEQ(*req.EventID))
	}
	if len(req.EventIDs) > 0 {
		query = query.Where(inboxevent.EventIDIn(req.EventIDs...))
	}
	if req.Subject != nil {
		query = query.Where(inboxevent.SubjectEQ(req.Subject.String()))
	}
	if req.Status != nil {
		query = query.Where(inboxevent.StatusEQ(inboxevent.Status(*req.Status)))
	}
	return query
}

func (r *InboxEventRepo) toModel(row *gen.InboxEvent) *model.InboxEvent {
	return &model.InboxEvent{
		ID: row.ID, EventID: row.EventID, BusinessIdempotencyKey: row.BusinessIdempotencyKey,
		Subject: commonenum.EventSubject(row.Subject), Payload: row.Payload,
		Status: commonenum.InboxEventStatus(row.Status), AttemptCount: row.AttemptCount,
		LastError: row.LastError, ProcessingStartedAt: row.ProcessingStartedAt, ProcessedAt: row.ProcessedAt,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}
