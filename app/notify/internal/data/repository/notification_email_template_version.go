package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationemailtemplateversion"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationEmailTemplateVersionRepo = (*NotificationEmailTemplateVersionRepo)(nil)

type NotificationEmailTemplateVersionRepo struct{ db *gen.Client }

func NewNotificationEmailTemplateVersionRepo(db *gen.Client) contractrepository.NotificationEmailTemplateVersionRepo {
	return &NotificationEmailTemplateVersionRepo{db: db}
}

func (r *NotificationEmailTemplateVersionRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationEmailTemplateVersionRepo) Get(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq) (*model.NotificationEmailTemplateVersion, error) {
	query := r.getClient(ctx).NotificationEmailTemplateVersion.Query().Where(notificationemailtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationemailtemplateversion.VersionEQ(*req.Version))
	}
	row, err := query.Order(gen.Desc(notificationemailtemplateversion.FieldVersion)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationEmailTemplateVersionRepo) List(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq) ([]*model.NotificationEmailTemplateVersion, error) {
	query := r.getClient(ctx).NotificationEmailTemplateVersion.Query().Where(notificationemailtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationemailtemplateversion.VersionEQ(*req.Version))
	}
	rows, err := query.Order(gen.Desc(notificationemailtemplateversion.FieldVersion)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationEmailTemplateVersion, _ int) *model.NotificationEmailTemplateVersion {
		return r.toModel(row)
	}), nil
}

func (r *NotificationEmailTemplateVersionRepo) Map(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq) (map[int64]*model.NotificationEmailTemplateVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationEmailTemplateVersion) (int64, *model.NotificationEmailTemplateVersion) {
		return row.ID, row
	}), nil
}

func (r *NotificationEmailTemplateVersionRepo) Page(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationEmailTemplateVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationEmailTemplateVersion.Query().Where(notificationemailtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationemailtemplateversion.VersionEQ(*req.Version))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(notificationemailtemplateversion.FieldVersion)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.NotificationEmailTemplateVersionPageResp{Rows: lo.Map(rows, func(row *gen.NotificationEmailTemplateVersion, _ int) *model.NotificationEmailTemplateVersion {
		return r.toModel(row)
	}), Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *NotificationEmailTemplateVersionRepo) Count(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq) (int, error) {
	query := r.getClient(ctx).NotificationEmailTemplateVersion.Query().Where(notificationemailtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationemailtemplateversion.VersionEQ(*req.Version))
	}
	return query.Count(ctx)
}

func (r *NotificationEmailTemplateVersionRepo) Exist(ctx context.Context, req *contractrepository.NotificationEmailTemplateVersionReq) (bool, error) {
	query := r.getClient(ctx).NotificationEmailTemplateVersion.Query().Where(notificationemailtemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationemailtemplateversion.VersionEQ(*req.Version))
	}
	return query.Exist(ctx)
}

func (r *NotificationEmailTemplateVersionRepo) Create(ctx context.Context, version *model.NotificationEmailTemplateVersion) (*model.NotificationEmailTemplateVersion, error) {
	row, err := r.getClient(ctx).NotificationEmailTemplateVersion.Create().SetRuleID(version.RuleID).SetVersion(version.Version).SetSubjectTemplate(version.SubjectTemplate).SetBodyTemplate(version.BodyTemplate).SetContentType(version.ContentType).SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationEmailTemplateVersionRepo) CreateIfAbsent(ctx context.Context, version *model.NotificationEmailTemplateVersion) error {
	return r.getClient(ctx).NotificationEmailTemplateVersion.Create().
		SetRuleID(version.RuleID).SetVersion(version.Version).
		SetSubjectTemplate(version.SubjectTemplate).SetBodyTemplate(version.BodyTemplate).SetContentType(version.ContentType).
		SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).
		OnConflictColumns(notificationemailtemplateversion.FieldRuleID, notificationemailtemplateversion.FieldVersion).
		DoNothing().Exec(ctx)
}

func (*NotificationEmailTemplateVersionRepo) toModel(row *gen.NotificationEmailTemplateVersion) *model.NotificationEmailTemplateVersion {
	if row == nil {
		return nil
	}
	return &model.NotificationEmailTemplateVersion{ID: row.ID, RuleID: row.RuleID, Version: row.Version, SubjectTemplate: row.SubjectTemplate, BodyTemplate: row.BodyTemplate, ContentType: row.ContentType, CreatedByID: row.CreatedByID, UpdatedByID: row.UpdatedByID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
