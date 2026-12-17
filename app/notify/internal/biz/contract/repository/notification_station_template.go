package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

type NotificationStationTemplateRepo interface {
	Upsert(ctx context.Context, template *model.NotificationStationTemplate) (*model.NotificationStationTemplate, error)
	BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationStationTemplate) error
	Get(ctx context.Context, req *NotificationStationTemplateReq) (*model.NotificationStationTemplate, error)
	List(ctx context.Context, req *NotificationStationTemplateReq) ([]*model.NotificationStationTemplate, error)
	Map(ctx context.Context, req *NotificationStationTemplateReq) (map[int64]*model.NotificationStationTemplate, error)
	Count(ctx context.Context, req *NotificationStationTemplateReq) (int, error)
	Page(ctx context.Context, req *NotificationStationTemplateReq, page *commonmodel.PageReq) (*NotificationStationTemplatePageResp, error)
	Exist(ctx context.Context, req *NotificationStationTemplateReq) (bool, error)
}

type NotificationStationTemplatePageResp struct {
	Rows []*model.NotificationStationTemplate
	Page *commonmodel.PageResp
}

type NotificationStationTemplateReq struct {
	Page    *commonmodel.PageReq
	ID      *int64
	IDs     []int64
	RuleID  *int64
	RuleIDs []int64
}
