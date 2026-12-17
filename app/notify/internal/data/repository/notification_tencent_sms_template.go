package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationtencentsmstemplate"

	utilent "common/pkg/util/ent"

	entsql "entgo.io/ent/dialect/sql"
)

var _ contractrepository.NotificationTencentSMSTemplateRepo = (*NotificationTencentSMSTemplateRepo)(nil)

type NotificationTencentSMSTemplateRepo struct {
	db *gen.Client
}

func NewNotificationTencentSMSTemplateRepo(
	db *gen.Client,
) contractrepository.NotificationTencentSMSTemplateRepo {
	return &NotificationTencentSMSTemplateRepo{
		db: db,
	}
}

func (r *NotificationTencentSMSTemplateRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *NotificationTencentSMSTemplateRepo) Upsert(ctx context.Context, template *model.NotificationTencentSMSTemplate) (*model.NotificationTencentSMSTemplate, error) {
	err := r.getClient(ctx).NotificationTencentSMSTemplate.Create().
		SetRuleID(template.RuleID).
		SetSmsSdkAppID(template.SMSSDKAppID).
		SetSignName(template.SignName).
		SetProviderTemplateID(template.ProviderTemplateID).
		SetParamTemplates(template.ParamTemplates).
		SetCreatedByID(template.CreatedByID).
		SetUpdatedByID(template.UpdatedByID).
		OnConflict(entsql.ConflictColumns(notificationtencentsmstemplate.FieldRuleID)).
		UpdateSmsSdkAppID().
		UpdateSignName().
		UpdateProviderTemplateID().
		UpdateParamTemplates().
		UpdateUpdatedByID().
		UpdateUpdatedAt().
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, &contractrepository.NotificationTencentSMSTemplateReq{
		RuleID: &template.RuleID,
	})
}

func (r *NotificationTencentSMSTemplateRepo) BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationTencentSMSTemplate) error {
	if len(templates) == 0 {
		return nil
	}
	creates := make([]*gen.NotificationTencentSMSTemplateCreate, 0, len(templates))
	for _, template := range templates {
		if template == nil {
			continue
		}
		creates = append(creates, r.getClient(ctx).NotificationTencentSMSTemplate.Create().
			SetRuleID(template.RuleID).
			SetSmsSdkAppID(template.SMSSDKAppID).
			SetSignName(template.SignName).
			SetProviderTemplateID(template.ProviderTemplateID).
			SetParamTemplates(template.ParamTemplates))
	}
	if len(creates) == 0 {
		return nil
	}
	return r.getClient(ctx).NotificationTencentSMSTemplate.CreateBulk(creates...).
		OnConflict(entsql.ConflictColumns(notificationtencentsmstemplate.FieldRuleID)).
		DoNothing().
		Exec(ctx)
}

func (r *NotificationTencentSMSTemplateRepo) Get(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq) (*model.NotificationTencentSMSTemplate, error) {
	list, err := r.List(ctx, req)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return list[0], nil
}

func (r *NotificationTencentSMSTemplateRepo) List(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq) ([]*model.NotificationTencentSMSTemplate, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplate.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.NotificationTencentSMSTemplate, 0, len(list))
	for _, item := range list {
		result = append(result, &model.NotificationTencentSMSTemplate{
			ID:                 item.ID,
			RuleID:             item.RuleID,
			SMSSDKAppID:        item.SmsSdkAppID,
			SignName:           item.SignName,
			ProviderTemplateID: item.ProviderTemplateID,
			ParamTemplates:     item.ParamTemplates,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
			CreatedByID:        item.CreatedByID,
			UpdatedByID:        item.UpdatedByID,
		})
	}
	return result, nil
}

func (r *NotificationTencentSMSTemplateRepo) Map(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq) (map[int64]*model.NotificationTencentSMSTemplate, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.NotificationTencentSMSTemplate, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *NotificationTencentSMSTemplateRepo) Count(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq) (int, error) {
	query := r.getClient(ctx).NotificationTencentSMSTemplate.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *NotificationTencentSMSTemplateRepo) Exist(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).NotificationTencentSMSTemplate.Query(), req).Exist(ctx)
}

func (r *NotificationTencentSMSTemplateRepo) Page(ctx context.Context, req *contractrepository.NotificationTencentSMSTemplateReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationTencentSMSTemplatePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationTencentSMSTemplate.Query()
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
	result := make([]*model.NotificationTencentSMSTemplate, 0, len(list))
	for _, item := range list {
		result = append(result, &model.NotificationTencentSMSTemplate{
			ID:                 item.ID,
			RuleID:             item.RuleID,
			SMSSDKAppID:        item.SmsSdkAppID,
			SignName:           item.SignName,
			ProviderTemplateID: item.ProviderTemplateID,
			ParamTemplates:     item.ParamTemplates,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		})
	}
	return &contractrepository.NotificationTencentSMSTemplatePageResp{
		Rows: result,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *NotificationTencentSMSTemplateRepo) getQuery(query *gen.NotificationTencentSMSTemplateQuery, req *contractrepository.NotificationTencentSMSTemplateReq) *gen.NotificationTencentSMSTemplateQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationtencentsmstemplate.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(notificationtencentsmstemplate.IDIn(req.IDs...))
	}
	if req.RuleID != nil {
		query = query.Where(notificationtencentsmstemplate.RuleIDEQ(*req.RuleID))
	}
	if len(req.RuleIDs) > 0 {
		query = query.Where(notificationtencentsmstemplate.RuleIDIn(req.RuleIDs...))
	}
	return query
}
