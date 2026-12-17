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

type CommentThankedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewCommentThankedHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *CommentThankedHandler {
	return &CommentThankedHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*CommentThankedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentCommentThank, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/comment_thanked.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/comment_thanked.zh_CN.content.txt")}}}
}

func (h *CommentThankedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetCommentThanked()
	if payload == nil {
		return errors.New("comment thanked payload is required")
	}
	if payload.GetCommentId() <= 0 || payload.GetSenderId() <= 0 {
		return nil
	}
	comment, err := h.contentClient.GetComment(ctx, payload.GetCommentId())
	if err != nil {
		return err
	}
	if comment == nil || comment.UserID <= 0 || comment.UserID == payload.GetSenderId() {
		return nil
	}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		users, err = h.userClient.MapAccounts(ctx, []int64{payload.GetSenderId(), comment.UserID})
		if err != nil {
			return err
		}
	}
	actorData := templatedata.User{ID: payload.GetSenderId()}
	if actor := users[payload.GetSenderId()]; actor != nil {
		actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
		if actorData.ID == 0 {
			actorData.ID = payload.GetSenderId()
		}
	}
	commentData := templatedata.Comment{
		ID: comment.ID, ArticleID: comment.ArticleID, Content: comment.Content,
		User:      templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname},
		ReplyUser: templatedata.User{ID: comment.ReplyUserID, Name: comment.ReplyUserName},
	}
	if comment.Article != nil {
		commentData.Article = templatedata.Article{ID: comment.Article.ID, Title: comment.Article.Title, Author: templatedata.User{ID: comment.Article.AuthorID, Name: comment.Article.AuthorName, Nickname: comment.Article.AuthorNickname}}
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentCommentThank, ActorUserID: new(payload.GetSenderId()), BusinessKey: new(fmt.Sprintf("content:comment-thanked:%d:%d", payload.GetCommentId(), payload.GetSenderId())), Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.CommentLiked{Comment: commentData, Actor: actorData}, Recipients: []*model.NotificationRecipient{{UserID: comment.UserID}}})
}
