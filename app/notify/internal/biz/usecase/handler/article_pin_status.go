package handler

import (
	"context"
	"errors"
	"fmt"

	commonenum "common/pkg/enum"
	commonproto "common/proto/gen/common/enums/event/v1"

	contractrpc "notify/internal/biz/contract/rpc"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

// ArticlePinStatusHandler 通知作者其文章的管理置顶状态变更。
type ArticlePinStatusHandler struct {
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticlePinStatusHandler(contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticlePinStatusHandler {
	return &ArticlePinStatusHandler{contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*ArticlePinStatusHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{
		{NotificationType: notifyenum.NotificationTypeContentArticleAdminPinned, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_admin_pinned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_admin_pinned.zh_CN.content.txt")}},
		{NotificationType: notifyenum.NotificationTypeContentArticleAdminUnpinned, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_admin_unpinned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_admin_unpinned.zh_CN.content.txt")}},
	}
}

func (h *ArticlePinStatusHandler) Handle(ctx context.Context, req *model.Event) error {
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
	var articleID, operatorUserID int64
	var reason string
	var pinned bool
	notificationType := notifyenum.NotificationTypeContentArticleAdminUnpinned
	switch req.Subject {
	case commonenum.EventSubjectContentArticleAdminPinned:
		payload := event.GetArticleAdminPinned()
		if payload == nil {
			return errors.New("article admin pinned payload is required")
		}
		articleID, operatorUserID, reason, pinned = payload.GetArticleId(), payload.GetOperatorUserId(), payload.GetReason(), true
		notificationType = notifyenum.NotificationTypeContentArticleAdminPinned
	case commonenum.EventSubjectContentArticleAdminUnpinned:
		payload := event.GetArticleAdminUnpinned()
		if payload == nil {
			return errors.New("article admin unpinned payload is required")
		}
		articleID, operatorUserID, reason = payload.GetArticleId(), payload.GetOperatorUserId(), payload.GetReason()
	default:
		return errors.New("article pin status subject is invalid")
	}
	if articleID <= 0 {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, articleID)
	if err != nil || article == nil || article.AuthorID <= 0 {
		return err
	}
	articleData := templatedata.Article{ID: article.ID, Title: article.Title, Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname}}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notificationType,
		ActorUserID:      new(operatorUserID),
		BusinessKey:      new(fmt.Sprintf("content:article-admin-pin:%t:%d:%s", pinned, articleID, event.GetEventId())),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templatedata.ArticlePinStatus{Article: articleData, Reason: reason},
		Recipients:       []*model.NotificationRecipient{{UserID: article.AuthorID}},
	})
}
