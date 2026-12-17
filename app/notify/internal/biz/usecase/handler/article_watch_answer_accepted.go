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

type ArticleWatchAnswerAcceptedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleWatchAnswerAcceptedHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticleWatchAnswerAcceptedHandler {
	return &ArticleWatchAnswerAcceptedHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*ArticleWatchAnswerAcceptedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticleWatchedAnswerAccepted, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_watch_answer_accepted.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_watch_answer_accepted.zh_CN.content.txt")}}}
}

func (h *ArticleWatchAnswerAcceptedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticleAcceptedAnswer()
	if payload == nil {
		return errors.New("article accepted answer payload is required")
	}
	if payload.GetArticleId() <= 0 || payload.GetSenderId() <= 0 {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil {
		return err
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
	articleData := templatedata.Article{}
	if article != nil {
		articleData = templatedata.Article{ID: article.ID, Title: article.Title, Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname}}
	}
	watcherIDs, err := h.contentClient.ListArticleWatchers(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	recipients := make([]*model.NotificationRecipient, 0, len(watcherIDs))
	for _, userID := range watcherIDs {
		if userID > 0 && userID != payload.GetSenderId() {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	businessKey := fmt.Sprintf("content:article-watch-answer-accepted:%d", payload.GetCommentId())
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleWatchedAnswerAccepted, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleWatchActivity{Article: articleData, Actor: actorData}, Recipients: recipients})
}
