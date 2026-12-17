package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

type NotificationEmailTemplateRepo interface {
	Upsert(ctx context.Context, template *model.NotificationEmailTemplate) (*model.NotificationEmailTemplate, error)
	BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationEmailTemplate) error
	Get(ctx context.Context, req *NotificationEmailTemplateReq) (*model.NotificationEmailTemplate, error)
	List(ctx context.Context, req *NotificationEmailTemplateReq) ([]*model.NotificationEmailTemplate, error)
	Map(ctx context.Context, req *NotificationEmailTemplateReq) (map[int64]*model.NotificationEmailTemplate, error)
	Count(ctx context.Context, req *NotificationEmailTemplateReq) (int, error)
	Page(ctx context.Context, req *NotificationEmailTemplateReq, page *commonmodel.PageReq) (*NotificationEmailTemplatePageResp, error)
	Exist(ctx context.Context, req *NotificationEmailTemplateReq) (bool, error)
}

type NotificationEmailTemplatePageResp struct {
	Rows []*model.NotificationEmailTemplate
	Page *commonmodel.PageResp
}

type NotificationEmailTemplateReq struct {
	Page    *commonmodel.PageReq
	ID      *int64
	IDs     []int64
	RuleID  *int64
	RuleIDs []int64
}
