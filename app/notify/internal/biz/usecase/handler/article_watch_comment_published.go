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

type ArticleWatchCommentPublishedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleWatchCommentPublishedHandler(
	userClient contractrpc.UserAccountRepo,
	contentClient contractrpc.ContentClient,
	notifyUsecase *usecase.NotifyUsecase,
) *ArticleWatchCommentPublishedHandler {
	return &ArticleWatchCommentPublishedHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (*ArticleWatchCommentPublishedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{
		NotificationType: notifyenum.NotificationTypeContentArticleWatchedCommentPublished,
		Channel:          notifyenum.NotificationChannelStation,
		Language:         notifyenum.LanguageZhCN,
		Enabled:          true,
		StationTemplate: &model.NotificationStationTemplateDefinition{
			TitleTemplate:   notifytemplate.MustReadTemplate("station/article_watch_comment_published.zh_CN.title.txt"),
			ContentTemplate: notifytemplate.MustReadTemplate("station/article_watch_comment_published.zh_CN.content.txt"),
		},
	}}
}

func (h *ArticleWatchCommentPublishedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetCommentPublished()
	if payload == nil {
		return errors.New("comment published payload is required")
	}
	if payload.GetCommentId() <= 0 {
		return nil
	}
	comment, err := h.contentClient.GetComment(ctx, payload.GetCommentId())
	if err != nil || comment == nil || comment.ArticleID <= 0 || comment.UserID <= 0 {
		return err
	}
	article, err := h.contentClient.GetArticle(ctx, comment.ArticleID)
	if err != nil {
		return err
	}
	actorData := templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname}
	if h.userClient != nil {
		users, err := h.userClient.MapAccounts(ctx, []int64{comment.UserID})
		if err != nil {
			return err
		}
		if actor := users[comment.UserID]; actor != nil {
			actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
			if actorData.ID == 0 {
				actorData.ID = comment.UserID
			}
		}
	}
	articleData := templatedata.Article{}
	if article != nil {
		articleData = templatedata.Article{ID: article.ID, Title: article.Title, Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname}}
	}
	watcherIDs, err := h.contentClient.ListArticleWatchers(ctx, comment.ArticleID)
	if err != nil {
		return err
	}
	recipients := make([]*model.NotificationRecipient, 0, len(watcherIDs))
	for _, userID := range watcherIDs {
		if userID > 0 && userID != comment.UserID {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	businessKey := fmt.Sprintf("content:article-watch-comment:%d", comment.ID)
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleWatchedCommentPublished, ActorUserID: new(comment.UserID), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleWatchActivity{Article: articleData, Actor: actorData}, Recipients: recipients})
}
