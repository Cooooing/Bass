package handler

import (
	"context"
	"errors"
	"fmt"

	commonproto "common/proto/gen/common/enums/event/v1"

	contractrpc "notify/internal/biz/contract/rpc"

	"common/pkg/util"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type GlobalChatMentionedHandler struct {
	userClient    contractrpc.UserAccountRepo
	notifyUsecase *usecase.NotifyUsecase
}

func NewGlobalChatMentionedHandler(userClient contractrpc.UserAccountRepo, notifyUsecase *usecase.NotifyUsecase) *GlobalChatMentionedHandler {
	return &GlobalChatMentionedHandler{userClient: userClient, notifyUsecase: notifyUsecase}
}

func (*GlobalChatMentionedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeIMGlobalChatMention, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/global_chat_mentioned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/global_chat_mentioned.zh_CN.content.txt")}}}
}

func (h *GlobalChatMentionedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetImGlobalChatMessageCreated()
	if payload == nil {
		return errors.New("global chat message payload is required")
	}
	if payload.GetMessageId() <= 0 || payload.GetSenderId() <= 0 {
		return nil
	}
	mentioned := map[int64]*model.UserAccount{}
	var err error
	if h.userClient != nil {
		mentioned, err = h.userClient.MapAccountsByNames(ctx, util.ParseAtUsernames(payload.GetContent()))
		if err != nil {
			return err
		}
	}
	actorData := templatedata.User{ID: payload.GetSenderId()}
	if h.userClient != nil {
		users, err := h.userClient.MapAccounts(ctx, []int64{payload.GetSenderId()})
		if err != nil {
			return err
		}
		if actor := users[payload.GetSenderId()]; actor != nil {
			actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
			if actorData.ID == 0 {
				actorData.ID = payload.GetSenderId()
			}
		}
	}
	recipients := make([]*model.NotificationRecipient, 0, len(mentioned))
	for userID := range mentioned {
		if userID != payload.GetSenderId() {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	businessKey := fmt.Sprintf("im:global-chat-mention:%d", payload.GetMessageId())
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeIMGlobalChatMention, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.GlobalChatMention{Actor: actorData}, Recipients: recipients})
}
