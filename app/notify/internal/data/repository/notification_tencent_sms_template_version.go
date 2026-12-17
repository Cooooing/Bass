package repository

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"

	contractrepository "notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationtencentsmstemplateversion"

	"github.com/samber/lo"
)

var _ contractrepository.NotificationTencentSMSTemplateVersionRepo = (*NotificationTencentSMSTemplateVersionRepo)(nil)

type NotificationTencentSMSTemplateVersionRepo struct{ db *gen.Client }

func NewNotificationTencentSMSTemplateVersionRepo(db *gen.Client) contractrepository.NotificationTencentSMSTemplateVersionRepo {
	return &NotificationTencentSMSTemplateVersionRepo{db: db}
}

func (r *NotificationTencentSMSTemplateVersionRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *NotificationTencentSMSTemplateVersionRepo) Get(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq) (*model.NotificationTencentSMSTemplateVersion, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Query().Where(notificationtencentsmstemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationtencentsmstemplateversion.VersionEQ(*req.Version))
	}
	row, err := query.Order(gen.Desc(notificationtencentsmstemplateversion.FieldVersion)).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationTencentSMSTemplateVersionRepo) List(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq) ([]*model.NotificationTencentSMSTemplateVersion, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Query().Where(notificationtencentsmstemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationtencentsmstemplateversion.VersionEQ(*req.Version))
	}
	rows, err := query.Order(gen.Desc(notificationtencentsmstemplateversion.FieldVersion)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.NotificationTencentSMSTemplateVersion, _ int) *model.NotificationTencentSMSTemplateVersion {
		return r.toModel(row)
	}), nil
}

func (r *NotificationTencentSMSTemplateVersionRepo) Map(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq) (map[int64]*model.NotificationTencentSMSTemplateVersion, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.Associate(rows, func(row *model.NotificationTencentSMSTemplateVersion) (int64, *model.NotificationTencentSMSTemplateVersion) {
		return row.ID, row
	}), nil
}

func (r *NotificationTencentSMSTemplateVersionRepo) Page(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationTencentSMSTemplateVersionPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Query().Where(notificationtencentsmstemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationtencentsmstemplateversion.VersionEQ(*req.Version))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(gen.Desc(notificationtencentsmstemplateversion.FieldVersion)).Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.NotificationTencentSMSTemplateVersionPageResp{Rows: lo.Map(rows, func(row *gen.NotificationTencentSMSTemplateVersion, _ int) *model.NotificationTencentSMSTemplateVersion {
		return r.toModel(row)
	}), Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *NotificationTencentSMSTemplateVersionRepo) Count(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq) (int, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Query().Where(notificationtencentsmstemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationtencentsmstemplateversion.VersionEQ(*req.Version))
	}
	return query.Count(ctx)
}

func (r *NotificationTencentSMSTemplateVersionRepo) Exist(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateVersionReq) (bool, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Query().Where(notificationtencentsmstemplateversion.RuleIDEQ(req.RuleID))
	if req.Version != nil {
		query = query.Where(notificationtencentsmstemplateversion.VersionEQ(*req.Version))
	}
	return query.Exist(ctx)
}

func (r *NotificationTencentSMSTemplateVersionRepo) Create(ctx context.Context, version *model.NotificationTencentSMSTemplateVersion) (*model.NotificationTencentSMSTemplateVersion, error) {
	row, err := r.getClient(ctx).NotificationTencentSMSTemplateVersion.Create().SetRuleID(version.RuleID).SetVersion(version.Version).SetSmsSdkAppID(version.SMSSDKAppID).SetSignName(version.SignName).SetProviderTemplateID(version.ProviderTemplateID).SetParamTemplates(version.ParamTemplates).SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toModel(row), nil
}

func (r *NotificationTencentSMSTemplateVersionRepo) CreateIfAbsent(ctx context.Context, version *model.NotificationTencentSMSTemplateVersion) error {
	return r.getClient(ctx).NotificationTencentSMSTemplateVersion.Create().
		SetRuleID(version.RuleID).SetVersion(version.Version).
		SetSmsSdkAppID(version.SMSSDKAppID).SetSignName(version.SignName).
		SetProviderTemplateID(version.ProviderTemplateID).SetParamTemplates(version.ParamTemplates).
		SetCreatedByID(version.CreatedByID).SetUpdatedByID(version.UpdatedByID).
		OnConflictColumns(notificationtencentsmstemplateversion.FieldRuleID, notificationtencentsmstemplateversion.FieldVersion).
		DoNothing().Exec(ctx)
}

func (*NotificationTencentSMSTemplateVersionRepo) toModel(row *gen.NotificationTencentSMSTemplateVersion) *model.NotificationTencentSMSTemplateVersion {
	if row == nil {
		return nil
	}
	return &model.NotificationTencentSMSTemplateVersion{ID: row.ID, RuleID: row.RuleID, Version: row.Version, SMSSDKAppID: row.SmsSdkAppID, SignName: row.SignName, ProviderTemplateID: row.ProviderTemplateID, ParamTemplates: row.ParamTemplates, CreatedByID: row.CreatedByID, UpdatedByID: row.UpdatedByID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
