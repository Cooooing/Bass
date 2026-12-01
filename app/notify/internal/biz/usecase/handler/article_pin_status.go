package handler

import (
	"context"
	"fmt"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

// ArticlePinStatusHandler 通知作者其文章的管理置顶状态变更。
type ArticlePinStatusHandler struct {
	contentClientHandler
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

func (h *ArticlePinStatusHandler) Handle(ctx context.Context, req *usecase.EventHandleReq) error {
	if req == nil || req.Event == nil || req.Event.GetEventId() == "" || h.contentClient == nil {
		return nil
	}
	articleID, operatorUserID, reason, pinned := h.articlePinStatusEvent(req)
	if articleID <= 0 {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, articleID)
	if err != nil || article == nil || article.AuthorID <= 0 {
		return err
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          req.Event.GetEventId(),
		NotificationType: req.NotificationType,
		ActorUserID:      new(operatorUserID),
		BusinessKey:      new(fmt.Sprintf("content:article-admin-pin:%t:%d:%s", pinned, articleID, req.Event.GetEventId())),
		Language:         req.Language,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templatedata.ArticlePinStatus{Article: h.articleTemplateData(article), Reason: reason},
		Recipients:       []*model.NotificationRecipient{{UserID: article.AuthorID}},
	})
}

func (*ArticlePinStatusHandler) articlePinStatusEvent(req *usecase.EventHandleReq) (articleID, operatorUserID int64, reason string, pinned bool) {
	if payload := req.Event.GetArticleAdminPinned(); payload != nil {
		return payload.GetArticleId(), payload.GetOperatorUserId(), payload.GetReason(), true
	}
	if payload := req.Event.GetArticleAdminUnpinned(); payload != nil {
		return payload.GetArticleId(), payload.GetOperatorUserId(), payload.GetReason(), false
	}
	return 0, 0, "", false
}
