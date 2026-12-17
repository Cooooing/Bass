package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

type NotificationLarkWebhookTemplateRepo interface {
	Upsert(ctx context.Context, template *model.NotificationLarkWebhookTemplate) (*model.NotificationLarkWebhookTemplate, error)
	BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationLarkWebhookTemplate) error
	Get(ctx context.Context, req *NotificationLarkWebhookTemplateReq) (*model.NotificationLarkWebhookTemplate, error)
	List(ctx context.Context, req *NotificationLarkWebhookTemplateReq) ([]*model.NotificationLarkWebhookTemplate, error)
	Map(ctx context.Context, req *NotificationLarkWebhookTemplateReq) (map[int64]*model.NotificationLarkWebhookTemplate, error)
	Count(ctx context.Context, req *NotificationLarkWebhookTemplateReq) (int, error)
	Page(ctx context.Context, req *NotificationLarkWebhookTemplateReq, page *commonmodel.PageReq) (*NotificationLarkWebhookTemplatePageResp, error)
	Exist(ctx context.Context, req *NotificationLarkWebhookTemplateReq) (bool, error)
}

type NotificationLarkWebhookTemplatePageResp struct {
	Rows []*model.NotificationLarkWebhookTemplate
	Page *commonmodel.PageResp
}

type NotificationLarkWebhookTemplateReq struct {
	Page    *commonmodel.PageReq
	ID      *int64
	IDs     []int64
	RuleID  *int64
	RuleIDs []int64
}
