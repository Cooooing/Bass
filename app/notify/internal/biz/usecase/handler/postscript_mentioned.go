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

type PostscriptMentionedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewPostscriptMentionedHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *PostscriptMentionedHandler {
	return &PostscriptMentionedHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*PostscriptMentionedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentPostscriptMention, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/postscript_mentioned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/postscript_mentioned.zh_CN.content.txt")}}}
}

func (h *PostscriptMentionedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	if h.contentClient == nil {
		return nil
	}
	payload := event.GetArticlePostscriptAdded()
	if payload == nil {
		return errors.New("article postscript added payload is required")
	}
	if payload.GetArticleId() <= 0 || payload.GetPostscriptId() <= 0 || payload.GetSenderId() <= 0 {
		return nil
	}
	postscript, err := h.contentClient.GetPostscript(ctx, payload.GetArticleId(), payload.GetPostscriptId())
	if err != nil || postscript == nil {
		return err
	}
	article, err := h.contentClient.GetArticle(ctx, postscript.ArticleID)
	if err != nil || article == nil {
		return err
	}
	mentioned := map[int64]*model.UserAccount{}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		mentioned, err = h.userClient.MapAccountsByNames(ctx, util.ParseAtUsernames(postscript.Content))
		if err != nil {
			return err
		}
		userIDs := []int64{payload.GetSenderId()}
		if article.AuthorID != 0 && article.AuthorID != payload.GetSenderId() {
			userIDs = append(userIDs, article.AuthorID)
		}
		users, err = h.userClient.MapAccounts(ctx, userIDs)
		if err != nil {
			return err
		}
	}
	if author := users[article.AuthorID]; author != nil {
		article.AuthorName = author.Name
		article.AuthorNickname = author.Nickname
	}
	actorData := templatedata.User{ID: payload.GetSenderId()}
	if actor := users[payload.GetSenderId()]; actor != nil {
		actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
		if actorData.ID == 0 {
			actorData.ID = payload.GetSenderId()
		}
	}
	articleData := templatedata.Article{ID: article.ID, Title: article.Title, Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname}}
	recipients := make([]*model.NotificationRecipient, 0, len(mentioned))
	for userID := range mentioned {
		if userID != payload.GetSenderId() {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	businessKey := fmt.Sprintf("content:postscript-mention:%d", postscript.ID)
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentPostscriptMention, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.PostscriptMention{Article: articleData, Actor: actorData}, Recipients: recipients})
}
