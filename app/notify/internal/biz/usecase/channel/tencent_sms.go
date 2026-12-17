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

type TencentSMSUsecase struct {
	tencentSMSDeliveryRepo     contractrepository.NotificationTencentSMSDeliveryRepo
	notificationRateLimitCache contractcache.NotificationRateLimitCache
	tencentSMSClient           contractrpc.TencentSMSClient
	smsEnabled                 bool
	rateLimitEnabled           bool
	rateLimitWindow            time.Duration
	rateLimitMaxCount          int64
}

func NewTencentSMSUsecase(
	conf *config.Bootstrap,
	tencentSMSDeliveryRepo contractrepository.NotificationTencentSMSDeliveryRepo,
	notificationRateLimitCache contractcache.NotificationRateLimitCache,
	tencentSMSClient contractrpc.TencentSMSClient,
) *TencentSMSUsecase {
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
	return &TencentSMSUsecase{
		tencentSMSDeliveryRepo:     tencentSMSDeliveryRepo,
		notificationRateLimitCache: notificationRateLimitCache,
		tencentSMSClient:           tencentSMSClient,
		smsEnabled:                 conf != nil && conf.GetBusiness() != nil && conf.GetBusiness().GetSms() != nil && conf.GetBusiness().GetSms().GetEnable(),
		rateLimitEnabled:           rateLimitEnabled,
		rateLimitWindow:            rateLimitWindow,
		rateLimitMaxCount:          rateLimitMaxCount,
	}
}

type TencentSMSProcessReq struct {
	NotificationContext *model.NotificationContext
	Rule                *model.NotificationRule
	AccountsByUserID    map[int64]*model.UserAccount
}

type TencentSMSSendReq struct {
	EventID            string
	NotificationType   notifyenum.NotificationType
	ReceiverID         *int64
	Phone              string
	SMSSDKAppID        string
	SignName           string
	ProviderTemplateID string
	TemplateParams     []string
}

func (u *TencentSMSUsecase) Process(ctx context.Context, req *TencentSMSProcessReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil || req.NotificationContext == nil || req.Rule == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if req.Rule.TencentSMSTemplate == nil {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if !u.smsEnabled {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if u.tencentSMSClient == nil {
		return notifyenum.NotificationChannelStatusInternalError, fmt.Errorf("tencent sms client is nil")
	}
	status := notifyenum.NotificationChannelStatusSkipped
	seen := map[string]struct{}{}
	for _, recipient := range req.NotificationContext.Recipients {
		phone := u.resolveRecipientPhone(recipient, req.AccountsByUserID)
		if phone == "" {
			continue
		}
		if _, ok := seen[phone]; ok {
			continue
		}
		seen[phone] = struct{}{}
		itemStatus, err := u.processRecipient(ctx, req, recipient, phone)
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

func (*TencentSMSUsecase) resolveRecipientPhone(recipient *model.NotificationRecipient, accountsByUserID map[int64]*model.UserAccount) string {
	if recipient == nil {
		return ""
	}
	phone := strings.TrimSpace(recipient.Phone)
	if phone == "" && recipient.UserID != 0 {
		if account := accountsByUserID[recipient.UserID]; account != nil {
			phone = strings.TrimSpace(account.Phone)
		}
	}
	return phone
}

func (u *TencentSMSUsecase) processRecipient(ctx context.Context, req *TencentSMSProcessReq, recipient *model.NotificationRecipient, phone string) (notifyenum.NotificationChannelStatus, error) {
	rendered, renderErr := req.Rule.TencentSMSTemplate.Render(ctx, req.NotificationContext.TemplateData)
	renderedOK := renderErr == nil
	if !renderedOK {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	var receiverID *int64
	if recipient.UserID != 0 {
		receiverID = new(recipient.UserID)
	}
	return u.Send(ctx, &TencentSMSSendReq{
		EventID:            req.NotificationContext.EventID,
		NotificationType:   req.NotificationContext.NotificationType,
		ReceiverID:         receiverID,
		Phone:              phone,
		SMSSDKAppID:        rendered.SMSSDKAppID,
		SignName:           rendered.SignName,
		ProviderTemplateID: rendered.ProviderTemplateID,
		TemplateParams:     rendered.TemplateParams,
	})
}

func (u *TencentSMSUsecase) Send(ctx context.Context, req *TencentSMSSendReq) (notifyenum.NotificationChannelStatus, error) {
	if req == nil || !u.smsEnabled {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	if u.tencentSMSClient == nil {
		return notifyenum.NotificationChannelStatusInternalError, fmt.Errorf("tencent sms client is nil")
	}
	if strings.TrimSpace(req.Phone) == "" {
		return notifyenum.NotificationChannelStatusSkipped, nil
	}
	delivery := &model.NotificationTencentSMSDelivery{
		EventID:            req.EventID,
		NotificationType:   req.NotificationType,
		ReceiverID:         req.ReceiverID,
		Phone:              req.Phone,
		SMSSDKAppID:        req.SMSSDKAppID,
		SignName:           req.SignName,
		ProviderTemplateID: req.ProviderTemplateID,
		TemplateParams:     req.TemplateParams,
		Status:             notifyenum.NotificationChannelStatusProcessing,
	}
	var err error
	delivery, err = u.tencentSMSDeliveryRepo.SaveOrGet(ctx, delivery)
	if err != nil {
		return notifyenum.NotificationChannelStatusInternalError, err
	}
	if delivery.Status == notifyenum.NotificationChannelStatusSucceeded || delivery.Status == notifyenum.NotificationChannelStatusRateLimited {
		return delivery.Status, nil
	}
	if u.rateLimitEnabled {
		allowed, err := u.notificationRateLimitCache.Allow(ctx, &contractcache.NotificationRateLimitSpec{Channel: notifyenum.NotificationChannelTencentSMS, Recipient: delivery.Phone, Window: u.rateLimitWindow, MaxCount: u.rateLimitMaxCount})
		if err != nil {
			return notifyenum.NotificationChannelStatusInternalError, err
		}
		if !allowed {
			if err := u.tencentSMSDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationTencentSMSDeliveryUpdateStatusReq{ID: delivery.ID, Status: notifyenum.NotificationChannelStatusRateLimited}); err != nil {
				return notifyenum.NotificationChannelStatusInternalError, err
			}
			return notifyenum.NotificationChannelStatusRateLimited, nil
		}
	}
	return u.sendTencentSMSDelivery(ctx, delivery)
}

func (u *TencentSMSUsecase) sendTencentSMSDelivery(ctx context.Context, delivery *model.NotificationTencentSMSDelivery) (notifyenum.NotificationChannelStatus, error) {
	result, err := u.tencentSMSClient.SendTencentSMS(ctx, &contractrpc.TencentSMSRequest{IdempotencyKey: strconv.FormatInt(delivery.ID, 10), Phone: delivery.Phone, SMSSDKAppID: delivery.SMSSDKAppID, SignName: delivery.SignName, ProviderTemplateID: delivery.ProviderTemplateID, TemplateParams: delivery.TemplateParams})
	if err != nil {
		statusErr := u.tencentSMSDeliveryRepo.UpdateStatus(context.WithoutCancel(ctx), &contractrepository.NotificationTencentSMSDeliveryUpdateStatusReq{
			ID: delivery.ID, Status: notifyenum.NotificationChannelStatusFailed, ProviderMessage: new(err.Error()),
		})
		return notifyenum.NotificationChannelStatusFailed, errors.Join(err, statusErr)
	}
	if result == nil {
		status := notifyenum.NotificationChannelStatusUnknown
		updateErr := u.tencentSMSDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationTencentSMSDeliveryUpdateStatusReq{ID: delivery.ID, Status: status})
		return status, errors.Join(updateErr, fmt.Errorf("tencent sms provider returned an empty response"))
	}
	status := result.Status
	if status != notifyenum.NotificationChannelStatusSucceeded && status != notifyenum.NotificationChannelStatusFailed {
		status = notifyenum.NotificationChannelStatusUnknown
	}
	var sentAt *time.Time
	if status == notifyenum.NotificationChannelStatusSucceeded {
		sentAt = new(time.Now())
	}
	err = u.tencentSMSDeliveryRepo.UpdateStatus(ctx, &contractrepository.NotificationTencentSMSDeliveryUpdateStatusReq{ID: delivery.ID, Status: status, ProviderRequestID: result.ProviderRequestID, ProviderCode: result.ProviderCode, ProviderMessage: result.ProviderMessage, SentAt: sentAt})
	if err == nil && status == notifyenum.NotificationChannelStatusFailed {
		err = fmt.Errorf("tencent sms provider rejected delivery")
	}
	return status, err
}
