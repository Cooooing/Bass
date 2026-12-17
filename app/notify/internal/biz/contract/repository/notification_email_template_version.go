package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

// NotificationEmailTemplateVersionRepo 管理邮件模板历史版本。
type NotificationEmailTemplateVersionRepo interface {
	Get(ctx context.Context, req *NotificationEmailTemplateVersionReq) (*model.NotificationEmailTemplateVersion, error)
	List(ctx context.Context, req *NotificationEmailTemplateVersionReq) ([]*model.NotificationEmailTemplateVersion, error)
	Map(ctx context.Context, req *NotificationEmailTemplateVersionReq) (map[int64]*model.NotificationEmailTemplateVersion, error)
	Page(ctx context.Context, req *NotificationEmailTemplateVersionReq, page *commonmodel.PageReq) (*NotificationEmailTemplateVersionPageResp, error)
	Count(ctx context.Context, req *NotificationEmailTemplateVersionReq) (int, error)
	Exist(ctx context.Context, req *NotificationEmailTemplateVersionReq) (bool, error)
	Create(ctx context.Context, version *model.NotificationEmailTemplateVersion) (*model.NotificationEmailTemplateVersion, error)
	CreateIfAbsent(ctx context.Context, version *model.NotificationEmailTemplateVersion) error
}

type NotificationEmailTemplateVersionReq struct {
	RuleID  int64
	Version *int64
}
type NotificationEmailTemplateVersionPageResp struct {
	Rows []*model.NotificationEmailTemplateVersion
	Page *commonmodel.PageResp
}
