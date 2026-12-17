//nolint:dupl // Each event handler owns its payload and template mapping.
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

type ArticleCollectedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleCollectedHandler(
	userClient contractrpc.UserAccountRepo,
	contentClient contractrpc.ContentClient,
	notifyUsecase *usecase.NotifyUsecase,
) *ArticleCollectedHandler {
	return &ArticleCollectedHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *ArticleCollectedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticleCollect, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_collected.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_collected.zh_CN.content.txt")}}}
}

func (h *ArticleCollectedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticleCollected()
	if payload == nil {
		return errors.New("article collected payload is required")
	}
	if payload.GetArticleId() == 0 {
		return nil
	}
	if h.contentClient == nil {
		return errors.New("content client is required")
	}
	article, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	if article == nil {
		return nil
	}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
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
		article.AuthorName, article.AuthorNickname = author.Name, author.Nickname
	}
	articleData := templatedata.Article{
		ID: article.ID, Title: article.Title,
		Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname},
	}
	actorData := templatedata.User{ID: payload.GetSenderId()}
	if actor := users[payload.GetSenderId()]; actor != nil {
		actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
		if actorData.ID == 0 {
			actorData.ID = payload.GetSenderId()
		}
	}
	recipients := []*model.NotificationRecipient{}
	if article.AuthorID != 0 && article.AuthorID != payload.GetSenderId() {
		recipients = append(recipients, &model.NotificationRecipient{UserID: article.AuthorID})
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeContentArticleCollect,
		ActorUserID:      new(payload.GetSenderId()),
		BusinessKey:      new(fmt.Sprintf("content:article-collected:%d:%d", payload.GetArticleId(), payload.GetSenderId())),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templatedata.ArticleActor{Article: articleData, Actor: actorData},
		Recipients:       recipients,
	})
}
