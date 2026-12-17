package repository

import (
	"context"

	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationemailannouncement"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationEmailAnnouncementRepo = (*NotificationEmailAnnouncementRepo)(nil)

type NotificationEmailAnnouncementRepo struct {
	db *gen.Client
}

func NewNotificationEmailAnnouncementRepo(db *gen.Client) contractrepository.NotificationEmailAnnouncementRepo {
	return &NotificationEmailAnnouncementRepo{db: db}
}

func (r *NotificationEmailAnnouncementRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationEmailAnnouncementRepo) Get(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq) (*model.NotificationEmailAnnouncement, error) {
	row, err := r.getQuery(r.getClient(ctx).NotificationEmailAnnouncement.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationEmailAnnouncementRepo) List(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq) ([]*model.NotificationEmailAnnouncement, error) {
	rows, err := r.getQuery(r.getClient(ctx).NotificationEmailAnnouncement.Query(), req).
		Order(gen.Desc(notificationemailannouncement.FieldCreatedAt), gen.Desc(notificationemailannouncement.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationEmailAnnouncement, _ int) *model.NotificationEmailAnnouncement {
		return r.toModel(row)
	}), nil
}

func (r *NotificationEmailAnnouncementRepo) Map(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq) (map[int64]*model.NotificationEmailAnnouncement, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationEmailAnnouncement) (int64, *model.NotificationEmailAnnouncement) {
		return row.ID, row
	}), nil
}

func (r *NotificationEmailAnnouncementRepo) Page(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationEmailAnnouncementPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).NotificationEmailAnnouncement.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(notificationemailannouncement.FieldCreatedAt), gen.Desc(notificationemailannouncement.FieldID)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.NotificationEmailAnnouncementPageResp{
		Rows: lo.Map(rows, func(row *gen.NotificationEmailAnnouncement, _ int) *model.NotificationEmailAnnouncement {
			return r.toModel(row)
		}),
		Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size},
	}, nil
}

func (r *NotificationEmailAnnouncementRepo) Count(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq) (int, error) {
	return r.getQuery(r.getClient(ctx).NotificationEmailAnnouncement.Query(), req).Count(ctx)
}

func (r *NotificationEmailAnnouncementRepo) Exist(ctx context.Context, req *contractrepository.NotificationEmailAnnouncementReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).NotificationEmailAnnouncement.Query(), req).Exist(ctx)
}

func (r *NotificationEmailAnnouncementRepo) Create(ctx context.Context, announcement *model.NotificationEmailAnnouncement) (*model.NotificationEmailAnnouncement, error) {
	row, err := r.getClient(ctx).NotificationEmailAnnouncement.Create().
		SetIsGlobal(announcement.IsGlobal).SetUserIds(announcement.UserIDs).SetSubject(announcement.Subject).
		SetHTMLBody(announcement.HTMLBody).SetNillableScheduledAt(announcement.ScheduledAt).SetCreatedByID(announcement.CreatedByID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationEmailAnnouncementRepo) DeleteByID(ctx context.Context, id int64) error {
	_, err := r.getClient(ctx).NotificationEmailAnnouncement.Delete().Where(notificationemailannouncement.IDEQ(id)).Exec(ctx)
	return err
}

func (r *NotificationEmailAnnouncementRepo) getQuery(query *gen.NotificationEmailAnnouncementQuery, req *contractrepository.NotificationEmailAnnouncementReq) *gen.NotificationEmailAnnouncementQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationemailannouncement.IDEQ(*req.ID))
	}
	if req.Subject != nil && *req.Subject != "" {
		query = query.Where(notificationemailannouncement.SubjectContains(*req.Subject))
	}
	if req.IsGlobal != nil {
		query = query.Where(notificationemailannouncement.IsGlobalEQ(*req.IsGlobal))
	}
	if req.ScheduledFrom != nil {
		query = query.Where(notificationemailannouncement.ScheduledAtGTE(*req.ScheduledFrom))
	}
	if req.ScheduledTo != nil {
		query = query.Where(notificationemailannouncement.ScheduledAtLTE(*req.ScheduledTo))
	}
	if req.CreatedFrom != nil {
		query = query.Where(notificationemailannouncement.CreatedAtGTE(*req.CreatedFrom))
	}
	if req.CreatedTo != nil {
		query = query.Where(notificationemailannouncement.CreatedAtLTE(*req.CreatedTo))
	}
	return query
}

func (r *NotificationEmailAnnouncementRepo) toModel(row *gen.NotificationEmailAnnouncement) *model.NotificationEmailAnnouncement {
	return &model.NotificationEmailAnnouncement{
		ID: row.ID, IsGlobal: row.IsGlobal, UserIDs: row.UserIds, Subject: row.Subject, HTMLBody: row.HTMLBody,
		ScheduledAt: row.ScheduledAt, CreatedByID: row.CreatedByID, CreatedAt: row.CreatedAt,
	}
}
