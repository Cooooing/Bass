package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

// NotificationLarkWebhookTemplateVersionRepo 管理 Lark webhook 模板历史版本。
type NotificationLarkWebhookTemplateVersionRepo interface {
	Get(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq) (*model.NotificationLarkWebhookTemplateVersion, error)
	List(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq) ([]*model.NotificationLarkWebhookTemplateVersion, error)
	Map(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq) (map[int64]*model.NotificationLarkWebhookTemplateVersion, error)
	Page(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq, page *commonmodel.PageReq) (*NotificationLarkWebhookTemplateVersionPageResp, error)
	Count(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq) (int, error)
	Exist(ctx context.Context, req *NotificationLarkWebhookTemplateVersionReq) (bool, error)
	Create(ctx context.Context, version *model.NotificationLarkWebhookTemplateVersion) (*model.NotificationLarkWebhookTemplateVersion, error)
	CreateIfAbsent(ctx context.Context, version *model.NotificationLarkWebhookTemplateVersion) error
}

type NotificationLarkWebhookTemplateVersionReq struct {
	RuleID  int64
	Version *int64
}
type NotificationLarkWebhookTemplateVersionPageResp struct {
	Rows []*model.NotificationLarkWebhookTemplateVersion
	Page *commonmodel.PageResp
}
