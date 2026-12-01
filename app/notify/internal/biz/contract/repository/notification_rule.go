package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type NotificationRuleRepo interface {
	Upsert(ctx context.Context, rule *model.NotificationRule) (*model.NotificationRule, error)
	BulkUpsert(ctx context.Context, rules []*model.NotificationRule) error
	Get(ctx context.Context, query *NotificationRuleQuery) (*model.NotificationRule, error)
	List(ctx context.Context, query *NotificationRuleQuery) ([]*model.NotificationRule, error)
	Map(ctx context.Context, query *NotificationRuleQuery) (map[int64]*model.NotificationRule, error)
	Count(ctx context.Context, query *NotificationRuleQuery) (int, error)
	Page(ctx context.Context, query *NotificationRuleQuery) (*NotificationRulePageResp, error)
}

type NotificationRulePageResp struct {
	Rows []*model.NotificationRule
	Page *commonmodel.PageResp
}

type NotificationRuleQuery struct {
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
