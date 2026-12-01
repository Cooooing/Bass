package usecase

import (
	"context"
	"fmt"
	"log/slog"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	channelusecase "notify/internal/biz/usecase/channel"
	notifyenum "notify/internal/enum"

	"github.com/samber/lo"
)

type NotifyUsecase struct {
	log                *slog.Logger
	userAccountRepo    contractrpc.UserAccountRepo
	templateUsecase    *TemplateUsecase
	stationUsecase     *channelusecase.StationUsecase
	emailUsecase       *channelusecase.EmailUsecase
	tencentSMSUsecase  *channelusecase.TencentSMSUsecase
	larkWebhookUsecase *channelusecase.LarkWebhookUsecase
}

func NewNotifyUsecase(
	logger *slog.Logger,
	userAccountRepo contractrpc.UserAccountRepo,
	templateUsecase *TemplateUsecase,
	stationUsecase *channelusecase.StationUsecase,
	emailUsecase *channelusecase.EmailUsecase,
	tencentSMSUsecase *channelusecase.TencentSMSUsecase,
	larkWebhookUsecase *channelusecase.LarkWebhookUsecase,
) *NotifyUsecase {
	return &NotifyUsecase{
		log:                logger,
		userAccountRepo:    userAccountRepo,
		templateUsecase:    templateUsecase,
		stationUsecase:     stationUsecase,
		emailUsecase:       emailUsecase,
		tencentSMSUsecase:  tencentSMSUsecase,
		larkWebhookUsecase: larkWebhookUsecase,
	}
}

type NotifySendReq struct {
	EventID          string
	NotificationType notifyenum.NotificationType
	ActorUserID      *int64
	BusinessKey      *string
	Language         notifyenum.Language
	Channels         []notifyenum.NotificationChannel
	TemplateData     templatedata.NotificationTemplateData
	Recipients       []*model.NotificationRecipient
}

func (u *NotifyUsecase) Send(ctx context.Context, req *NotifySendReq) error {
	if req == nil || req.EventID == "" || len(req.Channels) == 0 {
		return nil
	}
	notificationContext := u.newNotificationContext(req)
	if err := u.filterBlockedRecipients(ctx, notificationContext); err != nil {
		return err
	}
	rules, err := u.templateUsecase.ListEnabledRulesWithTemplates(ctx, &ListEnabledRulesWithTemplatesReq{NotificationType: req.NotificationType, Language: req.Language, Channels: req.Channels})
	if err != nil || len(rules) == 0 {
		return err
	}
	accountsByUserID, err := u.loadRecipientAccounts(ctx, notificationContext, rules)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if err := u.processChannel(ctx, notificationContext, rule, accountsByUserID); err != nil {
			return err
		}
	}
	return nil
}

func (*NotifyUsecase) newNotificationContext(req *NotifySendReq) *model.NotificationContext {
	return &model.NotificationContext{
		EventID:          req.EventID,
		NotificationType: req.NotificationType,
		ActorUserID:      req.ActorUserID,
		BusinessKey:      req.BusinessKey,
		Language:         req.Language,
		TemplateData:     req.TemplateData,
		Recipients:       req.Recipients,
	}
}

func (u *NotifyUsecase) filterBlockedRecipients(ctx context.Context, notificationContext *model.NotificationContext) error {
	if notificationContext.ActorUserID != nil && u.userAccountRepo != nil {
		targets := make([]int64, 0, len(notificationContext.Recipients))
		for _, recipient := range notificationContext.Recipients {
			if recipient != nil && recipient.UserID > 0 {
				targets = append(targets, recipient.UserID)
			}
		}
		statuses, filterErr := u.userAccountRepo.MapRelationStatuses(ctx, *notificationContext.ActorUserID, targets)
		if filterErr != nil {
			return filterErr
		}
		filtered := make([]*model.NotificationRecipient, 0, len(notificationContext.Recipients))
		for _, recipient := range notificationContext.Recipients {
			if recipient != nil && recipient.UserID > 0 {
				if status := statuses[recipient.UserID]; status != nil && (status.Blocking || status.BlockedBy) {
					continue
				}
			}
			filtered = append(filtered, recipient)
		}
		notificationContext.Recipients = filtered
	}
	return nil
}

func (u *NotifyUsecase) loadRecipientAccounts(ctx context.Context, notificationContext *model.NotificationContext, rules []*model.NotificationRule) (map[int64]*model.UserAccount, error) {
	needsContact := false
	for _, rule := range rules {
		if rule == nil || !rule.Enabled {
			continue
		}
		if rule.Channel == notifyenum.NotificationChannelEmail || rule.Channel == notifyenum.NotificationChannelTencentSMS {
			needsContact = true
			break
		}
	}
	accountsByUserID := map[int64]*model.UserAccount{}
	if needsContact && u.userAccountRepo != nil {
		userIDs := lo.Uniq(lo.FilterMap(notificationContext.Recipients, func(recipient *model.NotificationRecipient, _ int) (int64, bool) {
			return recipient.UserID, recipient != nil && recipient.UserID != 0 && (recipient.Email == "" || recipient.Phone == "")
		}))
		return u.userAccountRepo.MapAccounts(ctx, userIDs)
	}
	return accountsByUserID, nil
}

func (u *NotifyUsecase) processChannel(ctx context.Context, notificationContext *model.NotificationContext, rule *model.NotificationRule, accountsByUserID map[int64]*model.UserAccount) error {
	if rule == nil || !rule.Enabled {
		return nil
	}
	status := notifyenum.NotificationChannelStatusSkipped
	var err error
	switch rule.Channel {
	case notifyenum.NotificationChannelStation:
		status, err = u.stationUsecase.Process(ctx, &channelusecase.StationProcessReq{
			NotificationContext: notificationContext,
			Rule:                rule,
			AccountsByUserID:    accountsByUserID,
		})
	case notifyenum.NotificationChannelEmail:
		status, err = u.emailUsecase.Process(ctx, &channelusecase.EmailProcessReq{
			NotificationContext: notificationContext,
			Rule:                rule,
			AccountsByUserID:    accountsByUserID,
		})
	case notifyenum.NotificationChannelTencentSMS:
		status, err = u.tencentSMSUsecase.Process(ctx, &channelusecase.TencentSMSProcessReq{
			NotificationContext: notificationContext,
			Rule:                rule,
			AccountsByUserID:    accountsByUserID,
		})
	case notifyenum.NotificationChannelLarkWebhook:
		status, err = u.larkWebhookUsecase.Process(ctx, &channelusecase.LarkWebhookProcessReq{
			NotificationContext: notificationContext,
			Rule:                rule,
			AccountsByUserID:    accountsByUserID,
		})
	}
	if err != nil {
		return err
	}
	switch status {
	case notifyenum.NotificationChannelStatusProcessing, notifyenum.NotificationChannelStatusFailed, notifyenum.NotificationChannelStatusInternalError:
		return fmt.Errorf("notification channel not completed: event_id=%s channel=%s status=%s", notificationContext.EventID, rule.Channel, status)
	}
	return nil
}
