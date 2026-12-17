package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationstationtemplateversion"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationStationTemplateVersionRepo = (*NotificationStationTemplateVersionRepo)(nil)

type NotificationStationTemplateVersionRepo struct{ db *gen.Client }

func NewNotificationStationTemplateVersionRepo(db *gen.Client) contractrepository.NotificationStationTemplateVersionRepo {
	return &NotificationStationTemplateVersionRepo{db: db}
}

func (r *NotificationStationTemplateVersionRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationStationTemplateVersionRepo) Get(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq) (*model.NotificationStationTemplateVersion, error) {
	query := r.getClient(ctx).NotificationStationTemplateVersion.Query().Where(notificationstationtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationstationtemplateversion.VersionEQ(*req.Version))
	}
	row, err := query.Order(gen.Desc(notificationstationtemplateversion.FieldVersion)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationStationTemplateVersionRepo) List(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq) ([]*model.NotificationStationTemplateVersion, error) {
	query := r.getClient(ctx).NotificationStationTemplateVersion.Query().Where(notificationstationtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationstationtemplateversion.VersionEQ(*req.Version))
	}
	rows, err := query.Order(gen.Desc(notificationstationtemplateversion.FieldVersion)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationStationTemplateVersion, _ int) *model.NotificationStationTemplateVersion {
		return r.toModel(row)
	}), nil
}

func (r *NotificationStationTemplateVersionRepo) Map(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq) (map[int64]*model.NotificationStationTemplateVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationStationTemplateVersion) (int64, *model.NotificationStationTemplateVersion) {
		return row.ID, row
	}), nil
}

func (r *NotificationStationTemplateVersionRepo) Page(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationStationTemplateVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationStationTemplateVersion.Query().Where(notificationstationtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationstationtemplateversion.VersionEQ(*req.Version))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(notificationstationtemplateversion.FieldVersion)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.NotificationStationTemplateVersionPageResp{Rows: lo.Map(rows, func(row *gen.NotificationStationTemplateVersion, _ int) *model.NotificationStationTemplateVersion {
		return r.toModel(row)
	}), Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *NotificationStationTemplateVersionRepo) Count(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq) (int, error) {
	query := r.getClient(ctx).NotificationStationTemplateVersion.Query().Where(notificationstationtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationstationtemplateversion.VersionEQ(*req.Version))
	}
	return query.Count(ctx)
}

func (r *NotificationStationTemplateVersionRepo) Exist(ctx context.Context, req *contractrepository.NotificationStationTemplateVersionReq) (bool, error) {
	query := r.getClient(ctx).NotificationStationTemplateVersion.Query().Where(notificationstationtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationstationtemplateversion.VersionEQ(*req.Version))
	}
	return query.Exist(ctx)
}

func (r *NotificationStationTemplateVersionRepo) Create(ctx context.Context, version *model.NotificationStationTemplateVersion) (*model.NotificationStationTemplateVersion, error) {
	row, err := r.getClient(ctx).NotificationStationTemplateVersion.Create().SetRuleID(version.RuleID).SetVersion(version.Version).SetTitleTemplate(version.TitleTemplate).SetContentTemplate(version.ContentTemplate).SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationStationTemplateVersionRepo) CreateIfAbsent(ctx context.Context, version *model.NotificationStationTemplateVersion) error {
	return r.getClient(ctx).NotificationStationTemplateVersion.Create().
		SetRuleID(version.RuleID).SetVersion(version.Version).
		SetTitleTemplate(version.TitleTemplate).SetContentTemplate(version.ContentTemplate).
		SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).
		OnConflictColumns(notificationstationtemplateversion.FieldRuleID, notificationstationtemplateversion.FieldVersion).
		DoNothing().Exec(ctx)
}

func (*NotificationStationTemplateVersionRepo) toModel(row *gen.NotificationStationTemplateVersion) *model.NotificationStationTemplateVersion {
	if row == nil {
		return nil
	}
	return &model.NotificationStationTemplateVersion{ID: row.ID, RuleID: row.RuleID, Version: row.Version, TitleTemplate: row.TitleTemplate, ContentTemplate: row.ContentTemplate, CreatedByID: row.CreatedByID, UpdatedByID: row.UpdatedByID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
