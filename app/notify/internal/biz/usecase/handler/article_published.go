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

type ArticlePublishedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticlePublishedHandler(
	userClient contractrpc.UserAccountRepo,
	contentClient contractrpc.ContentClient,
	notifyUsecase *usecase.NotifyUsecase,
) *ArticlePublishedHandler {
	return &ArticlePublishedHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *ArticlePublishedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticlePublish, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_published.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_published.zh_CN.content.txt")}}}
}

func (h *ArticlePublishedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticlePublished()
	if payload == nil {
		return errors.New("article published payload is required")
	}
	if payload.GetArticleId() == 0 || h.contentClient == nil {
		return nil
	}
	articleResp, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	article := articleResp
	if article != nil && article.AuthorID != 0 {
		users := map[int64]*model.UserAccount{}
		if h.userClient != nil {
			users, err = h.userClient.MapAccounts(ctx, []int64{article.AuthorID})
			if err != nil {
				return err
			}
		}
		if author := users[article.AuthorID]; author != nil {
			article.AuthorName = author.Name
			article.AuthorNickname = author.Nickname
		}
	}
	articleData := templatedata.Article{}
	if article != nil {
		articleData = templatedata.Article{
			ID: article.ID, Title: article.Title,
			Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname},
		}
	}
	templateData := templatedata.ArticlePublished{Article: articleData}
	if article == nil || article.AuthorID == 0 || h.userClient == nil {
		return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
			EventID:          event.GetEventId(),
			NotificationType: notifyenum.NotificationTypeContentArticlePublish,
			ActorUserID:      new(article.AuthorID),
			Language:         notifyenum.LanguageZhCN,
			Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
			TemplateData:     templateData,
		})
	}
	followerResp, err := h.userClient.ListFollowerIDs(ctx, article.AuthorID)
	if err != nil {
		return err
	}
	recipients := make([]*model.NotificationRecipient, 0, len(followerResp))
	for _, followerID := range followerResp {
		if followerID == 0 || followerID == article.AuthorID {
			continue
		}
		recipients = append(recipients, &model.NotificationRecipient{
			UserID: followerID,
		})
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeContentArticlePublish,
		ActorUserID:      new(article.AuthorID),
		BusinessKey:      new(fmt.Sprintf("content:article-published:%d", article.ID)),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients:       recipients,
	})
}
