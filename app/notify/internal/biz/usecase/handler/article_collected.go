package handler

import (
	"context"
	"fmt"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type ArticleCollectedHandler struct {
	articleActorHandler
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

func (h *ArticleCollectedHandler) Handle(ctx context.Context, req *usecase.EventHandleReq) error {
	event := req.Event
	if event == nil || event.GetEventId() == "" {
		return nil
	}
	payload := event.GetArticleCollected()
	if payload == nil || payload.GetArticleId() == 0 {
		return nil
	}
	notificationContext, err := h.build(ctx, &articleActorBuildReq{
		EventID:   event.GetEventId(),
		ArticleID: payload.GetArticleId(),
		SenderID:  payload.GetSenderId(),
	})
	if err != nil || notificationContext == nil {
		return err
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: req.NotificationType,
		ActorUserID:      notificationContext.ActorUserID,
		BusinessKey:      new(fmt.Sprintf("content:article-collected:%d:%d", payload.GetArticleId(), payload.GetSenderId())),
		Language:         req.Language,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     notificationContext.TemplateData,
		Recipients:       notificationContext.Recipients,
	})
}
