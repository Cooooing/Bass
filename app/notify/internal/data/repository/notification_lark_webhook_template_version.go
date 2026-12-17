package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationlarkwebhooktemplateversion"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationLarkWebhookTemplateVersionRepo = (*NotificationLarkWebhookTemplateVersionRepo)(nil)

type NotificationLarkWebhookTemplateVersionRepo struct{ db *gen.Client }

func NewNotificationLarkWebhookTemplateVersionRepo(db *gen.Client) contractrepository.NotificationLarkWebhookTemplateVersionRepo {
	return &NotificationLarkWebhookTemplateVersionRepo{db: db}
}

func (r *NotificationLarkWebhookTemplateVersionRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Get(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq) (*model.NotificationLarkWebhookTemplateVersion, error) {
	query := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Query().Where(notificationlarkwebhooktemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationlarkwebhooktemplateversion.VersionEQ(*req.Version))
	}
	row, err := query.Order(gen.Desc(notificationlarkwebhooktemplateversion.FieldVersion)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationLarkWebhookTemplateVersionRepo) List(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq) ([]*model.NotificationLarkWebhookTemplateVersion, error) {
	query := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Query().Where(notificationlarkwebhooktemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationlarkwebhooktemplateversion.VersionEQ(*req.Version))
	}
	rows, err := query.Order(gen.Desc(notificationlarkwebhooktemplateversion.FieldVersion)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationLarkWebhookTemplateVersion, _ int) *model.NotificationLarkWebhookTemplateVersion {
		return r.toModel(row)
	}), nil
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Map(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq) (map[int64]*model.NotificationLarkWebhookTemplateVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationLarkWebhookTemplateVersion) (int64, *model.NotificationLarkWebhookTemplateVersion) {
		return row.ID, row
	}), nil
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Page(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationLarkWebhookTemplateVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Query().Where(notificationlarkwebhooktemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationlarkwebhooktemplateversion.VersionEQ(*req.Version))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(notificationlarkwebhooktemplateversion.FieldVersion)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.NotificationLarkWebhookTemplateVersionPageResp{Rows: lo.Map(rows, func(row *gen.NotificationLarkWebhookTemplateVersion, _ int) *model.NotificationLarkWebhookTemplateVersion {
		return r.toModel(row)
	}), Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Count(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq) (int, error) {
	query := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Query().Where(notificationlarkwebhooktemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationlarkwebhooktemplateversion.VersionEQ(*req.Version))
	}
	return query.Count(ctx)
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Exist(ctx context.Context, req *contractrepository.NotificationLarkWebhookTemplateVersionReq) (bool, error) {
	query := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Query().Where(notificationlarkwebhooktemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationlarkwebhooktemplateversion.VersionEQ(*req.Version))
	}
	return query.Exist(ctx)
}

func (r *NotificationLarkWebhookTemplateVersionRepo) Create(ctx context.Context, version *model.NotificationLarkWebhookTemplateVersion) (*model.NotificationLarkWebhookTemplateVersion, error) {
	create := r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Create().SetRuleID(version.RuleID).SetVersion(version.Version).SetWebhookID(version.WebhookID).SetToken(version.Token).SetMsgType(version.MsgType).SetContentTemplate(version.ContentTemplate).SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID)
	if version.Secret != "" {
		create.SetSecret(version.Secret)
	}
	row, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationLarkWebhookTemplateVersionRepo) CreateIfAbsent(ctx context.Context, version *model.NotificationLarkWebhookTemplateVersion) error {
	return r.getClient(ctx).NotificationLarkWebhookTemplateVersion.Create().
		SetRuleID(version.RuleID).SetVersion(version.Version).
		SetWebhookID(version.WebhookID).SetToken(version.Token).SetSecret(version.Secret).
		SetMsgType(version.MsgType).SetContentTemplate(version.ContentTemplate).
		SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).
		OnConflictColumns(notificationlarkwebhooktemplateversion.FieldRuleID, notificationlarkwebhooktemplateversion.FieldVersion).
		DoNothing().Exec(ctx)
}

func (*NotificationLarkWebhookTemplateVersionRepo) toModel(row *gen.NotificationLarkWebhookTemplateVersion) *model.NotificationLarkWebhookTemplateVersion {
	if row == nil {
		return nil
	}
	version := &model.NotificationLarkWebhookTemplateVersion{ID: row.ID, RuleID: row.RuleID, Version: row.Version, WebhookID: row.WebhookID, Token: row.Token, MsgType: row.MsgType, ContentTemplate: row.ContentTemplate, CreatedByID: row.CreatedByID, UpdatedByID: row.UpdatedByID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.Secret != nil {
		version.Secret = *row.Secret
	}
	return version
}
