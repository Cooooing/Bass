package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"
	"fmt"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/inboxevent"
	"notify/internal/data/gen/predicate"

	utilent "common/pkg/util/ent"
)

var _ contractrepository.InboxEventRepo = (*InboxEventRepo)(nil)

type InboxEventRepo struct {
	db *gen.Client
}

func NewInboxEventRepo(
	db *gen.Client,
) contractrepository.InboxEventRepo {
	return &InboxEventRepo{
		db: db,
	}
}

func (r *InboxEventRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *InboxEventRepo) SaveProcessing(ctx context.Context, req *contractrepository.InboxEventSaveProcessingReq) (*contractrepository.InboxEventSaveProcessingResp, error) {
	if req == nil {
		return nil, fmt.Errorf("inbox event save request is nil")
	}
	if req.EventID == "" {
		return nil, fmt.Errorf("event id is required")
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
	save, err := create.Save(ctx)
	if err == nil {
		return &contractrepository.InboxEventSaveProcessingResp{
			Event:   r.inboxEvent(save),
			Claimed: true,
		}, nil
	}
	if !gen.IsConstraintError(err) {
		return nil, err
	}

	exist, getErr := client.InboxEvent.Query().Where(inboxevent.EventIDEQ(req.EventID)).Only(ctx)
	duplicate := false
	if gen.IsNotFound(getErr) && req.BusinessIdempotencyKey != "" {
		exist, getErr = client.InboxEvent.Query().
			Where(inboxevent.BusinessIdempotencyKeyEQ(req.BusinessIdempotencyKey)).
			Only(ctx)
		duplicate = getErr == nil
	}
	if getErr != nil {
		return nil, getErr
	}
	return &contractrepository.InboxEventSaveProcessingResp{
		Event:     r.inboxEvent(exist),
		Claimed:   false,
		Duplicate: duplicate,
	}, nil
}

func (r *InboxEventRepo) Get(ctx context.Context, req *contractrepository.InboxEventReq) (*model.InboxEvent, error) {
	query := r.getClient(ctx).InboxEvent.Query()
	query = r.getQuery(query, req)
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.inboxEvent(row), nil
}

func (r *InboxEventRepo) List(ctx context.Context, req *contractrepository.InboxEventReq) ([]*model.InboxEvent, error) {
	query := r.getClient(ctx).InboxEvent.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.InboxEvent, 0, len(list))
	for _, row := range list {
		result = append(result, r.inboxEvent(row))
	}
	return result, nil
}

func (r *InboxEventRepo) Map(ctx context.Context, req *contractrepository.InboxEventReq) (map[int64]*model.
	InboxEvent, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.InboxEvent, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *InboxEventRepo) Count(ctx context.Context, req *contractrepository.InboxEventReq) (int, error) {
	query := r.getClient(ctx).InboxEvent.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *InboxEventRepo) Exist(ctx context.Context, req *contractrepository.InboxEventReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).InboxEvent.Query(), req).Exist(ctx)
}

func (r *InboxEventRepo) Page(ctx context.Context, req *contractrepository.InboxEventReq, pageReq *commonmodel.PageReq) (*contractrepository.InboxEventPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).InboxEvent.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.InboxEvent, 0, len(list))
	for _, row := range list {
		result = append(result, r.inboxEvent(row))
	}
	return &contractrepository.InboxEventPageResp{
		Rows: result,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *InboxEventRepo) ClaimRetry(ctx context.Context, req *contractrepository.InboxEventClaimRetryReq) (bool, error) {
	if req == nil {
		return false, fmt.Errorf("inbox event claim retry request is nil")
	}
	maxRetry := req.MaxRetry
	conditions := []predicate.InboxEvent{
		inboxevent.Or(
			inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusFailed)),
			inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusReceived)),
			inboxevent.And(
				inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
				inboxevent.ProcessingStartedAtLTE(req.Now.Add(-req.ProcessingTimeout)),
			),
		),
	}
	if maxRetry > 0 {
		conditions = append(conditions, inboxevent.AttemptCountLT(maxRetry))
	}
	count, err := r.getClient(ctx).InboxEvent.Update().
		Where(append([]predicate.InboxEvent{inboxevent.EventIDEQ(req.EventID)}, conditions...)...).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusProcessing)).
		SetProcessingStartedAt(req.Now).
		AddAttemptCount(1).
		ClearLastError().
		ClearProcessedAt().
		Save(ctx)
	if err != nil || count > 0 {
		return count > 0, err
	}
	if maxRetry > 0 {
		_, err = r.getClient(ctx).InboxEvent.Update().
			Where(
				inboxevent.EventIDEQ(req.EventID),
				inboxevent.AttemptCountGTE(maxRetry),
				inboxevent.Or(
					inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusFailed)),
					inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusReceived)),
					inboxevent.And(
						inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)),
						inboxevent.ProcessingStartedAtLTE(req.Now.Add(-req.ProcessingTimeout)),
					),
				),
			).
			SetStatus(inboxevent.Status(commonenum.InboxEventStatusDead)).
			Save(ctx)
	}
	return false, err
}

func (r *InboxEventRepo) MarkProcessed(ctx context.Context, req *contractrepository.InboxEventMarkProcessedReq) (bool, error) {
	if req == nil {
		return false, fmt.Errorf("inbox event mark processed request is nil")
	}
	if req.AttemptCount <= 0 {
		return false, fmt.Errorf("inbox event attempt count is required")
	}
	count, err := r.getClient(ctx).InboxEvent.Update().
		Where(inboxevent.EventIDEQ(req.EventID), inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)), inboxevent.AttemptCountEQ(req.AttemptCount)).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusProcessed)).
		SetProcessedAt(req.Now).
		ClearLastError().
		Save(ctx)
	return count > 0, err
}

func (r *InboxEventRepo) MarkFailed(ctx context.Context, req *contractrepository.InboxEventMarkFailedReq) (bool, error) {
	if req == nil {
		return false, fmt.Errorf("inbox event mark failed request is nil")
	}
	if req.AttemptCount <= 0 {
		return false, fmt.Errorf("inbox event attempt count is required")
	}
	maxRetry := req.MaxRetry
	lastError := req.LastError
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	event, err := r.getClient(ctx).InboxEvent.Query().
		Where(inboxevent.EventIDEQ(req.EventID), inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)), inboxevent.AttemptCountEQ(req.AttemptCount)).
		Only(ctx)
	if gen.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	status := commonenum.InboxEventStatusFailed
	if maxRetry > 0 && event.AttemptCount >= maxRetry {
		status = commonenum.InboxEventStatusDead
	}
	count, err := r.getClient(ctx).InboxEvent.Update().
		Where(inboxevent.EventIDEQ(req.EventID), inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)), inboxevent.AttemptCountEQ(req.AttemptCount)).
		SetStatus(inboxevent.Status(status)).
		SetLastError(lastError).
		Save(ctx)
	return count > 0, err
}

func (r *InboxEventRepo) MarkDead(ctx context.Context, req *contractrepository.InboxEventMarkDeadReq) (bool, error) {
	if req == nil {
		return false, fmt.Errorf("inbox event mark dead request is nil")
	}
	if req.AttemptCount <= 0 {
		return false, fmt.Errorf("inbox event attempt count is required")
	}
	lastError := req.LastError
	if len(lastError) > 255 {
		lastError = lastError[:255]
	}
	count, err := r.getClient(ctx).InboxEvent.Update().
		Where(inboxevent.EventIDEQ(req.EventID), inboxevent.StatusEQ(inboxevent.Status(commonenum.InboxEventStatusProcessing)), inboxevent.AttemptCountEQ(req.AttemptCount)).
		SetStatus(inboxevent.Status(commonenum.InboxEventStatusDead)).
		SetLastError(lastError).
		Save(ctx)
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

func (r *InboxEventRepo) inboxEvent(row *gen.InboxEvent) *model.InboxEvent {
	if row == nil {
		return nil
	}
	return &model.InboxEvent{
		ID:                     row.ID,
		EventID:                row.EventID,
		BusinessIdempotencyKey: row.BusinessIdempotencyKey,
		Subject:                commonenum.EventSubject(row.Subject),
		Payload:                row.Payload,
		Status:                 commonenum.InboxEventStatus(row.Status),
		AttemptCount:           row.AttemptCount,
		LastError:              row.LastError,
		ProcessingStartedAt:    row.ProcessingStartedAt,
		ProcessedAt:            row.ProcessedAt,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
}
