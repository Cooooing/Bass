package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

// NotificationStationTemplateVersionRepo 管理站内信模板历史版本。
type NotificationStationTemplateVersionRepo interface {
	Get(ctx context.Context, req *NotificationStationTemplateVersionReq) (*model.NotificationStationTemplateVersion, error)
	List(ctx context.Context, req *NotificationStationTemplateVersionReq) ([]*model.NotificationStationTemplateVersion, error)
	Map(ctx context.Context, req *NotificationStationTemplateVersionReq) (map[int64]*model.NotificationStationTemplateVersion, error)
	Page(ctx context.Context, req *NotificationStationTemplateVersionReq, page *commonmodel.PageReq) (*NotificationStationTemplateVersionPageResp, error)
	Count(ctx context.Context, req *NotificationStationTemplateVersionReq) (int, error)
	Exist(ctx context.Context, req *NotificationStationTemplateVersionReq) (bool, error)
	Create(ctx context.Context, version *model.NotificationStationTemplateVersion) (*model.NotificationStationTemplateVersion, error)
	CreateIfAbsent(ctx context.Context, version *model.NotificationStationTemplateVersion) error
}

type NotificationStationTemplateVersionReq struct {
	RuleID  int64
	Version *int64
}
type NotificationStationTemplateVersionPageResp struct {
	Rows []*model.NotificationStationTemplateVersion
	Page *commonmodel.PageResp
}
