package handler

import (
	"fmt"

	contractrpc "notify/internal/biz/contract/rpc"

	"context"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type UserFollowHandler struct {
	userClientHandler
	notifyUsecase *usecase.NotifyUsecase
}

func NewUserFollowHandler(
	userClient contractrpc.UserAccountRepo,
	notifyUsecase *usecase.NotifyUsecase,
) *UserFollowHandler {
	return &UserFollowHandler{
		userClient:    userClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *UserFollowHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{
		{
			NotificationType: notifyenum.NotificationTypeUserFollow,
			Channel:          notifyenum.NotificationChannelStation,
			Language:         notifyenum.LanguageZhCN,
			Enabled:          true,
			StationTemplate: &model.NotificationStationTemplateDefinition{
				TitleTemplate:   notifytemplate.MustReadTemplate("station/user_follow.zh_CN.title.txt"),
				ContentTemplate: notifytemplate.MustReadTemplate("station/user_follow.zh_CN.content.txt"),
			},
		},
	}
}

func (h *UserFollowHandler) Handle(ctx context.Context, req *usecase.EventHandleReq) error {
	event := req.Event
	if event == nil || event.GetEventId() == "" {
		return nil
	}
	payload := event.GetUserFollow()
	if payload == nil || payload.GetFollowedId() == 0 {
		return nil
	}
	users, err := h.loadAccounts(ctx, payload.GetSenderId(), payload.GetFollowedId())
	if err != nil {
		return err
	}
	templateData := templatedata.UserFollow{
		Follower: h.templateUser(payload.GetSenderId(), users[payload.GetSenderId()]),
		Followed: h.templateUser(payload.GetFollowedId(), users[payload.GetFollowedId()]),
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: req.NotificationType,
		ActorUserID:      new(payload.GetSenderId()),
		BusinessKey:      new(fmt.Sprintf("user-follow:v1:%d:%d", payload.GetSenderId(), payload.GetFollowedId())),
		Language:         req.Language,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients: []*model.NotificationRecipient{
			{UserID: payload.GetFollowedId()},
		},
	})
}
