package channel

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	contractcache "notify/internal/biz/contract/cache"
	contractrepository "notify/internal/biz/contract/repository"
	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
	"notify/internal/config"
	notifyenum "notify/internal/enum"
)

type EmailUsecase struct {
	emailDeliveryRepo          contractrepository.NotificationEmailDeliveryRepo
	notificationRateLimitCache contractcache.NotificationRateLimitCache
	emailClient                contractrpc.EmailClient
	rateLimitEnabled           bool
	rateLimitWindow            time.Duration
	rateLimitMaxCount          int64
}

func NewEmailUsecase(
	conf *config.Bootstrap,
	emailDeliveryRepo contractrepository.NotificationEmailDeliveryRepo,
	notificationRateLimitCache contractcache.NotificationRateLimitCache,
	emailClient contractrpc.EmailClient,
) *EmailUsecase {
	rateLimitEnabled := true
	rateLimitWindow := 5 * time.Minute
	rateLimitMaxCount := int64(5)
	if conf != nil && conf.GetBusiness() != nil && conf.GetBusiness().GetNotificationRateLimit() != nil {
		rateLimitEnabled = conf.GetBusiness().GetNotificationRateLimit().GetEnable()
		if conf.GetBusiness().GetNotificationRateLimit().GetWindow() != nil && conf.GetBusiness().GetNotificationRateLimit().GetWindow().AsDuration() > 0 {
			rateLimitWindow = conf.GetBusiness().GetNotificationRateLimit().GetWindow().AsDuration()
		}
		if conf.GetBusiness().GetNotificationRateLimit().GetMaxCount() > 0 {
			rateLimitMaxCount = conf.GetBusiness().GetNotificationRateLimit().GetMaxCount()
		}
	}
	return &EmailUsecase{
		emailDeliveryRepo:          emailDeliveryRepo,
		notificationRateLimitCache: notificationRateLimitCache,
		emailClient:                emailClient,
		rateLimitEnabled:           rateLimitEnabled,
		rateLimitWindow:            rateLimitWindow,
		rateLimitMaxCount:          rateLimitMaxCount,
	}
}

type EmailProcessReq struct {
	NotificationContext *model.NotificationContext
	Rule                *model.NotificationRule
	AccountsByUserID    map[int64]*model.UserAccount
}

func (u *EmailUsecase) Process(ctx context.Context, req *EmailProcessReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil || req.NotificationContext == nil || req.Rule == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if req.Rule.EmailTemplate == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if u.emailClient == nil {
		return notifyenum.NotificationChannelStatusInternalError, fmt.Errorf("email client is nil")
	}
	status := notifyenum.NotificationChannelStatusSkipped
	seen := map[string]struct{}{}
	for _, recipient := range req.NotificationContext.Recipients {
		toEmail := u.resolveRecipientEmail(recipient, req.AccountsByUserID)
		if toEmail == "" {
			continue
		}
		if _, ok := seen[toEmail]; ok {
			continue
		}
		seen[toEmail] = struct{}{}
		itemStatus, err := u.processRecipient(ctx, req, recipient, toEmail)
		if err != nil {
			return itemStatus, err
		}
		status = status.Merge(itemStatus)
		if status.Blocking() {
			return status, nil
		}
	}
	return status, nil
}

type EmailSendReq struct {
	EventID          string
	NotificationType notifyenum.NotificationType
	ReceiverID       *int64
	ToEmail          string
	Subject          string
	Body             string
	ContentType      string
}

func (u *EmailUsecase) Send(ctx context.Context, req *EmailSendReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	toEmail := strings.TrimSpace(req.ToEmail)
	if toEmail == "" {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	delivery, err := u.emailDeliveryRepo.SaveOrGet(ctx, &model.NotificationEmailDelivery{
		EventID:          req.EventID,
		NotificationType: req.NotificationType,
		ReceiverID:       req.ReceiverID,
		ToEmail:          toEmail,
		Subject:          req.Subject,
		Body:             req.Body,
		ContentType:      req.ContentType,
		Status:           notifyenum.NotificationChannelStatusProcessing,
	})
	if err != nil {
		return notifyenum.NotificationChannelStatusInternalError, err
	}
	if delivery.Status == notifyenum.NotificationChannelStatusSucceeded || delivery.Status == notifyenum.NotificationChannelStatusRateLimited {
		return delivery.Status, nil
	}
	if u.emailClient == nil {
		err := u.emailDeliveryRepo.UpdateStatus(context.WithoutCancel(ctx), &contractrepository.NotificationEmailDeliveryUpdateStatusReq{
			ID: delivery.ID, Status: notifyenum.NotificationChannelStatusInternalError,
			ProviderResp: new("email client is nil"),
		})
		return notifyenum.NotificationChannelStatusInternalError, err
	}
	if u.rateLimitEnabled {
		allowed, err := u.notificationRateLimitCache.Allow(ctx, &contractcache.NotificationRateLimitSpec{Channel: notifyenum.NotificationChannelEmail, Recipient: delivery.ToEmail, Window: u.rateLimitWindow, MaxCount: u.rateLimitMaxCount})
		if err != nil {
			return notifyenum.NotificationChannelStatusInternalError, err
		}
		if !allowed {
			if err := u.emailDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationEmailDeliveryUpdateStatusReq{ID: delivery.ID, Status: notifyenum.NotificationChannelStatusRateLimited}); err != nil {
				return notifyenum.NotificationChannelStatusInternalError, err
			}
			return notifyenum.NotificationChannelStatusRateLimited, nil
		}
	}
	return u.sendEmailDelivery(ctx, delivery)
}

func (*EmailUsecase) resolveRecipientEmail(recipient *model.NotificationRecipient, accountsByUserID map[int64]*model.UserAccount) string {
	if recipient == nil {
		return ""
	}
	toEmail := strings.TrimSpace(recipient.Email)
	if toEmail == "" && recipient.UserID != 0 {
		if account := accountsByUserID[recipient.UserID]; account != nil {
			toEmail = strings.TrimSpace(account.Email)
		}
	}
	return toEmail
}

func (u *EmailUsecase) processRecipient(ctx context.Context, req *EmailProcessReq, recipient *model.NotificationRecipient, toEmail string) (notifyenum.NotificationChannelStatus, error) {
	rendered, renderErr := req.Rule.EmailTemplate.Render(ctx, req.NotificationContext.TemplateData)
	renderedOK := renderErr == nil
	if !renderedOK {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	var receiverID *int64
	if recipient.UserID != 0 {
		receiverID = new(recipient.UserID)
	}
	return u.Send(ctx, &EmailSendReq{
		EventID:          req.NotificationContext.EventID,
		NotificationType: req.NotificationContext.NotificationType,
		ReceiverID:       receiverID,
		ToEmail:          toEmail,
		Subject:          rendered.Subject,
		Body:             rendered.Body,
		ContentType:      rendered.ContentType,
	})
}

func (u *EmailUsecase) sendEmailDelivery(ctx context.Context, delivery *model.NotificationEmailDelivery) (notifyenum.NotificationChannelStatus, error) {
	result, err := u.emailClient.SendEmail(ctx, &contractrpc.EmailRequest{IdempotencyKey: strconv.FormatInt(delivery.ID, 10), ToEmail: delivery.ToEmail, Subject: delivery.Subject, Body: delivery.Body, ContentType: delivery.ContentType})
	if err != nil {
		statusErr := u.emailDeliveryRepo.UpdateStatus(context.WithoutCancel(ctx), &contractrepository.NotificationEmailDeliveryUpdateStatusReq{
			ID: delivery.ID, Status: notifyenum.NotificationChannelStatusFailed, ProviderResp: new(err.Error()),
		})
		return notifyenum.NotificationChannelStatusFailed, errors.Join(err, statusErr)
	}
	if result == nil {
		status := notifyenum.NotificationChannelStatusUnknown
		return status, u.emailDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationEmailDeliveryUpdateStatusReq{ID: delivery.ID, Status: status})
	}
	status := result.Status
	if status != notifyenum.NotificationChannelStatusSucceeded && status != notifyenum.NotificationChannelStatusFailed {
		status = notifyenum.NotificationChannelStatusUnknown
	}
	var sentAt *time.Time
	if status == notifyenum.NotificationChannelStatusSucceeded {
		sentAt = new(time.Now())
	}
	err = u.emailDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationEmailDeliveryUpdateStatusReq{ID: delivery.ID, Status: status, ProviderMessageID: result.ProviderMessageID, ProviderResp: result.ProviderResp, SentAt: sentAt})
	if err == nil && status == notifyenum.NotificationChannelStatusFailed {
		err = fmt.Errorf("email provider rejected delivery")
	}
	return status, err
}
