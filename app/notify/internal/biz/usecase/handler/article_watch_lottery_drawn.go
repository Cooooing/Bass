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

type ArticleWatchLotteryDrawnHandler struct {
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleWatchLotteryDrawnHandler(contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticleWatchLotteryDrawnHandler {
	return &ArticleWatchLotteryDrawnHandler{contentClient: contentClient, notifyUsecase: notifyUsecase}
}
func (*ArticleWatchLotteryDrawnHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticleWatchedLotteryDrawn, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_watch_lottery_drawn.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_watch_lottery_drawn.zh_CN.content.txt")}}}
}

func (h *ArticleWatchLotteryDrawnHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticleLotteryDrawn()
	if payload == nil {
		return errors.New("article lottery drawn payload is required")
	}
	if payload.GetArticleId() <= 0 {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	articleData := templatedata.Article{}
	if article != nil {
		articleData = templatedata.Article{ID: article.ID, Title: article.Title, Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname}}
	}
	participantIDs, err := h.contentClient.ListLotteryParticipants(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	watcherIDs, err := h.contentClient.ListArticleWatchers(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	seen := map[int64]struct{}{}
	recipients := make([]*model.NotificationRecipient, 0, len(participantIDs)+len(watcherIDs)+1)
	for _, userID := range append(append([]int64{article.AuthorID}, participantIDs...), watcherIDs...) {
		if userID > 0 {
			if _, ok := seen[userID]; !ok {
				recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
				seen[userID] = struct{}{}
			}
		}
	}
	businessKey := fmt.Sprintf("content:article-watch-lottery-drawn:%d", payload.GetArticleId())
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleWatchedLotteryDrawn, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleWatchActivity{Article: articleData}, Recipients: recipients})
}
