package handler

import (
	"context"
	"errors"

	commonproto "common/proto/gen/common/enums/event/v1"

	contractrpc "notify/internal/biz/contract/rpc"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type UserRegisterHandler struct {
	userClient    contractrpc.UserAccountRepo
	notifyUsecase *usecase.NotifyUsecase
}

func NewUserRegisterHandler(
	userClient contractrpc.UserAccountRepo,
	notifyUsecase *usecase.NotifyUsecase,
) *UserRegisterHandler {
	return &UserRegisterHandler{
		userClient:    userClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *UserRegisterHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{
		{
			NotificationType: notifyenum.NotificationTypeUserRegister,
			Channel:          notifyenum.NotificationChannelStation,
			Language:         notifyenum.LanguageZhCN,
			Enabled:          true,
			StationTemplate: &model.NotificationStationTemplateDefinition{
				TitleTemplate:   notifytemplate.MustReadTemplate("station/user_register.zh_CN.title.txt"),
				ContentTemplate: notifytemplate.MustReadTemplate("station/user_register.zh_CN.content.txt"),
			},
		},
	}
}

func (h *UserRegisterHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetUserRegister()
	if payload == nil {
		return errors.New("user register payload is required")
	}
	if payload.GetUserId() == 0 {
		return nil
	}
	userData := templatedata.User{ID: payload.GetUserId()}
	if h.userClient != nil {
		users, err := h.userClient.MapAccounts(ctx, []int64{payload.GetUserId()})
		if err != nil {
			return err
		}
		if user := users[payload.GetUserId()]; user != nil {
			userData.ID, userData.Name, userData.Nickname = user.ID, user.Name, user.Nickname
			if userData.ID == 0 {
				userData.ID = payload.GetUserId()
			}
		}
	}
	templateData := templatedata.UserRegister{
		User: userData,
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeUserRegister,
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients: []*model.NotificationRecipient{
			{UserID: payload.GetUserId()},
		},
	})
}
