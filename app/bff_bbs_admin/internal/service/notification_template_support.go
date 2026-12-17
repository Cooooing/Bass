package service

import (
	"context"

	"common/pkg/client/rpc"

	"bff_bbs_admin/internal/biz/usecase"
)

type NotificationTemplateSupport struct {
	*NotificationAdminSupport
}

func NewNotificationTemplateSupport(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationTemplateSupport {
	return &NotificationTemplateSupport{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationTemplateSupport) templateAccountNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	accounts, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(accounts))
	for id, account := range accounts {
		names[id] = account.Name
	}
	return names, nil
}
