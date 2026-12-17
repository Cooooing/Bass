package repository

import (
	"context"

	commonmodel "common/pkg/model"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationstationannouncement"

	utilent "common/pkg/util/ent"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationStationAnnouncementRepo = (*NotificationStationAnnouncementRepo)(nil)

type NotificationStationAnnouncementRepo struct {
	db *gen.Client
}

func NewNotificationStationAnnouncementRepo(db *gen.Client) contractrepository.NotificationStationAnnouncementRepo {
	return &NotificationStationAnnouncementRepo{db: db}
}

func (r *NotificationStationAnnouncementRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationStationAnnouncementRepo) Get(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq) (*model.NotificationStationAnnouncement, error) {
	row, err := r.getQuery(r.getClient(ctx).NotificationStationAnnouncement.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationStationAnnouncementRepo) List(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq) ([]*model.NotificationStationAnnouncement, error) {
	rows, err := r.getQuery(r.getClient(ctx).NotificationStationAnnouncement.Query(), req).
		Order(gen.Desc(notificationstationannouncement.FieldCreatedAt), gen.Desc(notificationstationannouncement.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationStationAnnouncement, _ int) *model.NotificationStationAnnouncement {
		return r.toModel(row)
	}), nil
}

func (r *NotificationStationAnnouncementRepo) Map(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq) (map[int64]*model.NotificationStationAnnouncement, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationStationAnnouncement) (int64, *model.NotificationStationAnnouncement) {
		return row.ID, row
	}), nil
}

func (r *NotificationStationAnnouncementRepo) Page(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationStationAnnouncementPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getQuery(r.getClient(ctx).NotificationStationAnnouncement.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.
		Order(gen.Desc(notificationstationannouncement.FieldCreatedAt), gen.Desc(notificationstationannouncement.FieldID)).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := lo.Map(rows, func(row *gen.NotificationStationAnnouncement, _ int) *model.NotificationStationAnnouncement {
		return r.toModel(row)
	})
	return &contractrepository.NotificationStationAnnouncementPageResp{
		Rows: items,
		Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size},
	}, nil
}

func (r *NotificationStationAnnouncementRepo) Count(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq) (int, error) {
	return r.getQuery(r.getClient(ctx).NotificationStationAnnouncement.Query(), req).Count(ctx)
}

func (r *NotificationStationAnnouncementRepo) Exist(ctx context.Context, req *contractrepository.NotificationStationAnnouncementReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).NotificationStationAnnouncement.Query(), req).Exist(ctx)
}

func (r *NotificationStationAnnouncementRepo) Create(ctx context.Context, announcement *model.NotificationStationAnnouncement) (*model.NotificationStationAnnouncement, error) {
	row, err := r.getClient(ctx).NotificationStationAnnouncement.Create().
		SetIsGlobal(announcement.IsGlobal).
		SetUserIds(announcement.UserIDs).
		SetTitle(announcement.Title).
		SetContent(announcement.Content).
		SetNillableScheduledAt(announcement.ScheduledAt).
		SetCreatedByID(announcement.CreatedByID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationStationAnnouncementRepo) DeleteByID(ctx context.Context, id int64) error {
	_, err := r.getClient(ctx).NotificationStationAnnouncement.Delete().Where(notificationstationannouncement.IDEQ(id)).Exec(ctx)
	return err
}

func (r *NotificationStationAnnouncementRepo) getQuery(query *gen.NotificationStationAnnouncementQuery, req *contractrepository.NotificationStationAnnouncementReq) *gen.NotificationStationAnnouncementQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationstationannouncement.IDEQ(*req.ID))
	}
	if req.Title != nil && *req.Title != "" {
		query = query.Where(notificationstationannouncement.TitleContains(*req.Title))
	}
	if req.IsGlobal != nil {
		query = query.Where(notificationstationannouncement.IsGlobalEQ(*req.IsGlobal))
	}
	if req.ScheduledFrom != nil {
		query = query.Where(notificationstationannouncement.ScheduledAtGTE(*req.ScheduledFrom))
	}
	if req.ScheduledTo != nil {
		query = query.Where(notificationstationannouncement.ScheduledAtLTE(*req.ScheduledTo))
	}
	if req.CreatedFrom != nil {
		query = query.Where(notificationstationannouncement.CreatedAtGTE(*req.CreatedFrom))
	}
	if req.CreatedTo != nil {
		query = query.Where(notificationstationannouncement.CreatedAtLTE(*req.CreatedTo))
	}
	return query
}

func (r *NotificationStationAnnouncementRepo) toModel(row *gen.NotificationStationAnnouncement) *model.NotificationStationAnnouncement {
	return &model.NotificationStationAnnouncement{
		ID:          row.ID,
		IsGlobal:    row.IsGlobal,
		UserIDs:     row.UserIds,
		Title:       row.Title,
		Content:     row.Content,
		ScheduledAt: row.ScheduledAt,
		CreatedByID: row.CreatedByID,
		CreatedAt:   row.CreatedAt,
	}
}
