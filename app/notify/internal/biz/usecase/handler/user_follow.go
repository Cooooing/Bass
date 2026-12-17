package handler

import (
	"context"
	"errors"
	"fmt"

	commonproto "common/proto/gen/common/enums/event/v1"

	contractrpc "notify/internal/biz/contract/rpc"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type UserFollowHandler struct {
	userClient    contractrpc.UserAccountRepo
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

func (h *UserFollowHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetUserFollow()
	if payload == nil {
		return errors.New("user follow payload is required")
	}
	if payload.GetFollowedId() == 0 {
		return nil
	}
	users := map[int64]*model.UserAccount{}
	var err error
	if h.userClient != nil {
		users, err = h.userClient.MapAccounts(ctx, []int64{payload.GetSenderId(), payload.GetFollowedId()})
		if err != nil {
			return err
		}
	}
	follower := templatedata.User{ID: payload.GetSenderId()}
	if user := users[payload.GetSenderId()]; user != nil {
		follower.ID, follower.Name, follower.Nickname = user.ID, user.Name, user.Nickname
		if follower.ID == 0 {
			follower.ID = payload.GetSenderId()
		}
	}
	followed := templatedata.User{ID: payload.GetFollowedId()}
	if user := users[payload.GetFollowedId()]; user != nil {
		followed.ID, followed.Name, followed.Nickname = user.ID, user.Name, user.Nickname
		if followed.ID == 0 {
			followed.ID = payload.GetFollowedId()
		}
	}
	templateData := templatedata.UserFollow{
		Follower: follower,
		Followed: followed,
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeUserFollow,
		ActorUserID:      new(payload.GetSenderId()),
		BusinessKey:      new(fmt.Sprintf("user-follow:v1:%d:%d", payload.GetSenderId(), payload.GetFollowedId())),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients: []*model.NotificationRecipient{
			{UserID: payload.GetFollowedId()},
		},
	})
}
