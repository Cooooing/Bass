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

// ArticleAcceptedAnswerHandler 向被采纳回答的作者发送站内信。
type ArticleAcceptedAnswerHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewArticleAcceptedAnswerHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *ArticleAcceptedAnswerHandler {
	return &ArticleAcceptedAnswerHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (*ArticleAcceptedAnswerHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{
		NotificationType: notifyenum.NotificationTypeContentArticleAcceptAnswer,
		Channel:          notifyenum.NotificationChannelStation,
		Language:         notifyenum.LanguageZhCN,
		Enabled:          true,
		StationTemplate: &model.NotificationStationTemplateDefinition{
			TitleTemplate:   notifytemplate.MustReadTemplate("station/article_answer_accepted.zh_CN.title.txt"),
			ContentTemplate: notifytemplate.MustReadTemplate("station/article_answer_accepted.zh_CN.content.txt"),
		},
	}}
}

func (h *ArticleAcceptedAnswerHandler) Handle(ctx context.Context, req *model.Event) error {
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
	if payload.GetArticleId() <= 0 || payload.GetCommentId() <= 0 {
		return nil
	}
	comment, err := h.contentClient.GetComment(ctx, payload.GetCommentId())
	if err != nil {
		return err
	}
	if comment == nil || comment.ArticleID != payload.GetArticleId() || comment.UserID <= 0 || comment.UserID == payload.GetSenderId() {
		return nil
	}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		users, err = h.userClient.MapAccounts(ctx, []int64{payload.GetSenderId(), comment.UserID})
		if err != nil {
			return err
		}
	}
	author := templatedata.User{ID: payload.GetSenderId()}
	if user := users[payload.GetSenderId()]; user != nil {
		author.ID, author.Name, author.Nickname = user.ID, user.Name, user.Nickname
		if author.ID == 0 {
			author.ID = payload.GetSenderId()
		}
	}
	var articleData templatedata.Article
	if article := comment.Article; article != nil {
		articleData = templatedata.Article{
			ID: article.ID, Title: article.Title,
			Author: templatedata.User{ID: article.AuthorID, Name: article.AuthorName, Nickname: article.AuthorNickname},
		}
	}
	commentData := templatedata.Comment{
		ID: comment.ID, ArticleID: comment.ArticleID, Content: comment.Content,
		User:      templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname},
		ReplyUser: templatedata.User{ID: comment.ReplyUserID, Name: comment.ReplyUserName},
		Article:   articleData,
	}
	businessKey := fmt.Sprintf("content:article-answer-accepted:%d:%d", payload.GetArticleId(), payload.GetCommentId())
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentArticleAcceptAnswer, ActorUserID: new(payload.GetSenderId()), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.ArticleAnswerAccepted{Comment: commentData, Author: author}, Recipients: []*model.NotificationRecipient{{UserID: comment.UserID}}})
}
