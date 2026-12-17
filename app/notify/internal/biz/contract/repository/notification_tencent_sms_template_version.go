package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

// NotificationTencentSMSTemplateVersionRepo 管理腾讯云短信模板历史版本。
type NotificationTencentSMSTemplateVersionRepo interface {
	Get(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq) (*model.NotificationTencentSMSTemplateVersion, error)
	List(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq) ([]*model.NotificationTencentSMSTemplateVersion, error)
	Map(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq) (map[int64]*model.NotificationTencentSMSTemplateVersion, error)
	Page(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq, page *commonmodel.PageReq) (*NotificationTencentSMSTemplateVersionPageResp, error)
	Count(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq) (int, error)
	Exist(ctx context.Context, req *NotificationTencentSMSTemplateVersionReq) (bool, error)
	Create(ctx context.Context, version *model.NotificationTencentSMSTemplateVersion) (*model.NotificationTencentSMSTemplateVersion, error)
	CreateIfAbsent(ctx context.Context, version *model.NotificationTencentSMSTemplateVersion) error
}

type NotificationTencentSMSTemplateVersionReq struct {
	RuleID  int64
	Version *int64
}
type NotificationTencentSMSTemplateVersionPageResp struct {
	Rows []*model.NotificationTencentSMSTemplateVersion
	Page *commonmodel.PageResp
}
