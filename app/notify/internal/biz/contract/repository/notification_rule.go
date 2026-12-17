package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationRuleRepo interface {
	Upsert(ctx context.Context, rule *model.NotificationRule) (*model.NotificationRule, error)
	BulkCreateIfAbsent(ctx context.Context, rules []*model.NotificationRule) error
	Get(ctx context.Context, req *NotificationRuleReq) (*model.NotificationRule, error)
	Lock(ctx context.Context, id int64) error
	List(ctx context.Context, req *NotificationRuleReq) ([]*model.NotificationRule, error)
	Map(ctx context.Context, req *NotificationRuleReq) (map[int64]*model.NotificationRule, error)
	Count(ctx context.Context, req *NotificationRuleReq) (int, error)
	Page(ctx context.Context, req *NotificationRuleReq, page *commonmodel.PageReq) (*NotificationRulePageResp, error)
	Exist(ctx context.Context, req *NotificationRuleReq) (bool, error)
}

type NotificationRulePageResp struct {
	Rows []*model.NotificationRule
	Page *commonmodel.PageResp
}

type NotificationRuleReq struct {
	Page              *commonmodel.PageReq
	ID                *int64
	IDs               []int64
	NotificationType  *notifyenum.NotificationType
	NotificationTypes []notifyenum.NotificationType
	Channel           *notifyenum.NotificationChannel
	Channels          []notifyenum.NotificationChannel
	Language          *notifyenum.Language
	Languages         []notifyenum.Language
	Enabled           *bool
}
