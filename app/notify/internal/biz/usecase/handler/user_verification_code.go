package handler

import (
	"context"
	"errors"

	commonenum "common/pkg/enum"
	commonproto "common/proto/gen/common/enums/event/v1"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type UserVerificationCodeHandler struct {
	notifyUsecase *usecase.NotifyUsecase
}

func NewUserVerificationCodeHandler(
	notifyUsecase *usecase.NotifyUsecase,
) *UserVerificationCodeHandler {
	return &UserVerificationCodeHandler{
		notifyUsecase: notifyUsecase,
	}
}

func (h *UserVerificationCodeHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{
		{
			NotificationType: notifyenum.NotificationTypeUserEmailVerificationCode,
			Channel:          notifyenum.NotificationChannelEmail,
			Language:         notifyenum.LanguageZhCN,
			Enabled:          true,
			EmailTemplate: &model.NotificationEmailTemplateDefinition{
				SubjectTemplate: notifytemplate.MustReadTemplate("email/user_email_verification_code.zh_CN.subject.txt"),
				BodyTemplate:    notifytemplate.MustReadTemplate("email/user_email_verification_code.zh_CN.body.html"),
				ContentType:     "text/html",
			},
		},
		{
			NotificationType: notifyenum.NotificationTypeUserPhoneVerificationCode,
			Channel:          notifyenum.NotificationChannelTencentSMS,
			Language:         notifyenum.LanguageZhCN,
			Enabled:          true,
			TencentSMSTemplate: &model.NotificationTencentSMSTemplateDefinition{
				ParamTemplates: []string{"{{.Code}}"},
			},
		},
	}
}

func (h *UserVerificationCodeHandler) Handle(ctx context.Context, req *model.Event) error {
	if req == nil || req.RawPayload == "" {
		return errors.New("event message is required")
	}
	var event commonproto.Event
	if err := protojson.Unmarshal([]byte(req.RawPayload), &event); err != nil {
		return err
	}
	if event.GetEventId() == "" {
		return errors.New("event ID is required")
	}
	switch req.Subject {
	case commonenum.EventSubjectUserEmailVerificationCode:
		payload := event.GetUserEmailVerificationCode()
		if payload == nil {
			return errors.New("email verification payload is required")
		}
		if payload.GetEmail() == "" || payload.GetCode() == "" {
			return nil
		}
		return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
			EventID:          event.GetEventId(),
			NotificationType: notifyenum.NotificationTypeUserEmailVerificationCode,
			Language:         notifyenum.LanguageZhCN,
			Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelEmail},
			TemplateData: templatedata.VerificationCode{
				Code:           payload.GetCode(),
				ExpiresSeconds: payload.GetExpiresSeconds(),
			},
			Recipients: []*model.NotificationRecipient{
				{Email: payload.GetEmail()},
			},
		})
	case commonenum.EventSubjectUserPhoneVerificationCode:
		payload := event.GetUserPhoneVerificationCode()
		if payload == nil {
			return errors.New("phone verification payload is required")
		}
		if payload.GetPhone() == "" || payload.GetCode() == "" {
			return nil
		}
		return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
			EventID:          event.GetEventId(),
			NotificationType: notifyenum.NotificationTypeUserPhoneVerificationCode,
			Language:         notifyenum.LanguageZhCN,
			Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelTencentSMS},
			TemplateData: templatedata.VerificationCode{
				Code:           payload.GetCode(),
				ExpiresSeconds: payload.GetExpiresSeconds(),
			},
			Recipients: []*model.NotificationRecipient{
				{Phone: payload.GetPhone()},
			},
		})
	default:
		return errors.New("verification code subject is invalid")
	}
}
