package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
)

type NotificationTencentSMSTemplateRepo interface {
	Upsert(ctx context.Context, template *model.NotificationTencentSMSTemplate) (*model.NotificationTencentSMSTemplate, error)
	BulkCreateIfAbsent(ctx context.Context, templates []*model.NotificationTencentSMSTemplate) error
	Get(ctx context.Context, req *NotificationTencentSMSTemplateReq) (*model.NotificationTencentSMSTemplate, error)
	List(ctx context.Context, req *NotificationTencentSMSTemplateReq) ([]*model.NotificationTencentSMSTemplate, error)
	Map(ctx context.Context, req *NotificationTencentSMSTemplateReq) (map[int64]*model.NotificationTencentSMSTemplate, error)
	Count(ctx context.Context, req *NotificationTencentSMSTemplateReq) (int, error)
	Page(ctx context.Context, req *NotificationTencentSMSTemplateReq, page *commonmodel.PageReq) (*NotificationTencentSMSTemplatePageResp, error)
	Exist(ctx context.Context, req *NotificationTencentSMSTemplateReq) (bool, error)
}

type NotificationTencentSMSTemplatePageResp struct {
	Rows []*model.NotificationTencentSMSTemplate
	Page *commonmodel.PageResp
}

type NotificationTencentSMSTemplateReq struct {
	Page    *commonmodel.PageReq
	ID      *int64
	IDs     []int64
	RuleID  *int64
	RuleIDs []int64
}
