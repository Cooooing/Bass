package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	"notify/internal/data/gen"
	"notify/internal/data/gen/notificationstationtemplate"

	utilent "common/pkg/util/ent"

	entsql "entgo.io/ent/dialect/sql"
)

var _ contractrepository.NotificationStationTemplateRepo = (*NotificationStationTemplateRepo)(nil)

type NotificationStationTemplateRepo struct {
	db *gen.Client
}

func NewNotificationStationTemplateRepo(
	db *gen.Client,
) contractrepository.NotificationStationTemplateRepo {
	return &NotificationStationTemplateRepo{
		db: db,
	}
}

func (r *NotificationStationTemplateRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *NotificationStationTemplateRepo) Upsert(ctx context.Context, template *model.NotificationStationTemplate) (*model.NotificationStationTemplate, error) {
	err := r.getClient(ctx).NotificationStationTemplate.Create().
		SetRuleID(template.RuleID).
		SetTitleTemplate(template.TitleTemplate).
		SetContentTemplate(template.ContentTemplate).
		SetCreatedByID(template.CreatedByID).
		SetUpdatedByID(template.UpdatedByID).
		OnConflict(entsql.ConflictColumns(notificationstationtemplate.FieldRuleID)).
		UpdateTitleTemplate().
		UpdateContentTemplate().
		UpdateUpdatedByID().
		UpdateUpdatedAt().
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, &contractrepository.NotificationStationTemplateReq{
		RuleID: &template.RuleID,
	})
}

func (r *NotificationStationTemplateRepo) BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationStationTemplate) error {
	if len(templates) == 0 {
		return nil
	}
	creates := make([]*gen.NotificationStationTemplateCreate, 0, len(templates))
	for _, template := range templates {
		if template == nil {
			continue
		}
		creates = append(creates, r.getClient(ctx).NotificationStationTemplate.Create().
			SetRuleID(template.RuleID).
			SetTitleTemplate(template.TitleTemplate).
			SetContentTemplate(template.ContentTemplate))
	}
	if len(creates) == 0 {
		return nil
	}
	return r.getClient(ctx).NotificationStationTemplate.CreateBulk(creates...).
		OnConflict(entsql.ConflictColumns(notificationstationtemplate.FieldRuleID)).
		DoNothing().
		Exec(ctx)
}

func (r *NotificationStationTemplateRepo) Get(ctx context.Context, req *contractrepository.NotificationStationTemplateReq) (*model.NotificationStationTemplate, error) {
	list, err := r.List(ctx, req)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return list[0], nil
}

func (r *NotificationStationTemplateRepo) List(ctx context.Context, req *contractrepository.NotificationStationTemplateReq) ([]*model.NotificationStationTemplate, error) {
	query := r.getClient(ctx).NotificationStationTemplate.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.NotificationStationTemplate, 0, len(list))
	for _, item := range list {
		result = append(result, &model.NotificationStationTemplate{
			ID:              item.ID,
			RuleID:          item.RuleID,
			TitleTemplate:   item.TitleTemplate,
			ContentTemplate: item.ContentTemplate,
			CreatedAt:       item.CreatedAt,
			UpdatedAt:       item.UpdatedAt,
			CreatedByID:     item.CreatedByID,
			UpdatedByID:     item.UpdatedByID,
		})
	}
	return result, nil
}

func (r *NotificationStationTemplateRepo) Map(ctx context.Context, req *contractrepository.NotificationStationTemplateReq) (map[int64]*model.NotificationStationTemplate, error) {
	list, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.NotificationStationTemplate, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *NotificationStationTemplateRepo) Count(ctx context.Context, req *contractrepository.NotificationStationTemplateReq) (int, error) {
	query := r.getClient(ctx).NotificationStationTemplate.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *NotificationStationTemplateRepo) Exist(ctx context.Context, req *contractrepository.NotificationStationTemplateReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).NotificationStationTemplate.Query(), req).Exist(ctx)
}

func (r *NotificationStationTemplateRepo) Page(ctx context.Context, req *contractrepository.NotificationStationTemplateReq, pageReq *commonmodel.PageReq) (*contractrepository.NotificationStationTemplatePageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).NotificationStationTemplate.Query()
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
	result := make([]*model.NotificationStationTemplate, 0, len(list))
	for _, item := range list {
		result = append(result, &model.NotificationStationTemplate{
			ID:              item.ID,
			RuleID:          item.RuleID,
			TitleTemplate:   item.TitleTemplate,
			ContentTemplate: item.ContentTemplate,
			CreatedAt:       item.CreatedAt,
			UpdatedAt:       item.UpdatedAt,
		})
	}
	return &contractrepository.NotificationStationTemplatePageResp{
		Rows: result,
		Page: &commonmodel.PageResp{
			Total: int64(total),
			Page:  page.Page,
			Size:  page.Size,
		},
	}, nil
}

func (r *NotificationStationTemplateRepo) getQuery(query *gen.NotificationStationTemplateQuery, req *contractrepository.NotificationStationTemplateReq) *gen.NotificationStationTemplateQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(notificationstationtemplate.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(notificationstationtemplate.IDIn(req.IDs...))
	}
	if req.RuleID != nil {
		query = query.Where(notificationstationtemplate.RuleIDEQ(*req.RuleID))
	}
	if len(req.RuleIDs) > 0 {
		query = query.Where(notificationstationtemplate.RuleIDIn(req.RuleIDs...))
	}
	return query
}
