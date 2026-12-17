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

type ArticleMentionedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleMentionedHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticleMentionedHandler {
	return &ArticleMentionedHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*ArticleMentionedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticleMention, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_mentioned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_mentioned.zh_CN.content.txt")}}}
}

func (h *ArticleMentionedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticlePublished()
	if payload == nil {
		return errors.New("article published payload is required")
	}
	if payload.GetArticleId() <= 0 {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil || article == nil || article.AuthorID <= 0 {
		return err
	}
	mentioned := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		mentioned, err = h.userClient.MapAccountsByNames(ctx, util.ParseAtUsernames(article.Content))
		if err != nil {
			return err
		}
	}
	var author *model.UserAccount
	if h.userClient != nil && article.AuthorID != 0 {
		users, err := h.userClient.MapAccounts(ctx, []int64{article.AuthorID})
		if err != nil {
			return err
		}
		author = users[article.AuthorID]
	}
	recipients := make([]*model.NotificationRecipient, 0, len(mentioned))
	for userID := range mentioned {
		if userID != article.AuthorID {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	authorData := templatedata.User{ID: article.AuthorID}
	if author != nil {
		authorData.ID, authorData.Name, authorData.Nickname = author.ID, author.Name, author.Nickname
		if authorData.ID == 0 {
			authorData.ID = article.AuthorID
		}
	}
	articleData := templatedata.Article{
		ID: article.ID, Title: article.Title,
		Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname},
	}
	businessKey := fmt.Sprintf("content:article-mention:%d", article.ID)
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleMention, ActorUserID: new(article.AuthorID), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleMention{Article: articleData, Actor: authorData}, Recipients: recipients})
}
