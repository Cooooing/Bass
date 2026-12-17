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

// ArticleLotteryWonHandler 向抽奖中奖者发送站内信。
type ArticleLotteryWonHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleLotteryWonHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticleLotteryWonHandler {
	return &ArticleLotteryWonHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*ArticleLotteryWonHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentArticleLotteryWon, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/article_lottery_won.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/article_lottery_won.zh_CN.content.txt")}}}
}

func (h *ArticleLotteryWonHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetArticleLotteryWon()
	if payload == nil {
		return errors.New("article lottery won payload is required")
	}
	if payload.GetArticleId() <= 0 || payload.GetWinnerId() <= 0 || payload.GetWinnerId() == payload.GetSenderId() {
		return nil
	}
	article, err := h.contentClient.GetArticle(ctx, payload.GetArticleId())
	if err != nil {
		return err
	}
	var author *model.UserAccount
	if h.userClient != nil && payload.GetSenderId() != 0 {
		users, err := h.userClient.MapAccounts(ctx, []int64{payload.GetSenderId()})
		if err != nil {
			return err
		}
		author = users[payload.GetSenderId()]
	}
	authorData := templatedata.User{ID: payload.GetSenderId()}
	if author != nil {
		authorData.ID, authorData.Name, authorData.Nickname = author.ID, author.Name, author.Nickname
		if authorData.ID == 0 {
			authorData.ID = payload.GetSenderId()
		}
	}
	var articleData templatedata.Article
	if article != nil {
		articleData = templatedata.Article{
			ID: article.ID, Title: article.Title,
			Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname},
		}
	}
	businessKey := fmt.Sprintf("content:article-lottery-won:%d:%d", payload.GetArticleId(), payload.GetWinnerId())
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleLotteryWon, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleLotteryWon{Article: articleData, Author: authorData, Prize: fmt.Sprintf("奖项 #%d", payload.GetPrizeId())}, Recipients: []*model.NotificationRecipient{{UserID: payload.GetWinnerId()}}})
}
