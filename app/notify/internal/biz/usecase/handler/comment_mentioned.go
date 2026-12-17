package handler

import (
	"context"
	"errors"
	"fmt"

	commonproto "common/proto/gen/common/enums/event/v1"

	contractrpc "notify/internal/biz/contract/rpc"

	"common/pkg/util"

	"google.golang.org/protobuf/encoding/protojson"

	"notify/internal/biz/model"
	templatedata "notify/internal/biz/model/template_data"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"
	notifytemplate "notify/template"
)

type CommentMentionedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewCommentMentionedHandler(userClient contractrpc.UserAccountRepo, contentClient contractrpc.ContentClient, notifyUsecase *usecase.NotifyUsecase) *CommentMentionedHandler {
	return &CommentMentionedHandler{userClient: userClient, contentClient: contentClient, notifyUsecase: notifyUsecase}
}

func (*CommentMentionedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentCommentMention, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/comment_mentioned.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/comment_mentioned.zh_CN.content.txt")}}}
}

func (h *CommentMentionedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	if err != nil || comment == nil || comment.UserID <= 0 {
		return err
	}
	mentioned := map[int64]*model.UserAccount{}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		mentioned, err = h.userClient.MapAccountsByNames(ctx, util.ParseAtUsernames(comment.Content))
		if err != nil {
			return err
		}
		articleAuthorID := int64(0)
		if comment.Article != nil {
			articleAuthorID = comment.Article.AuthorID
		}
		userIDs := []int64{comment.UserID}
		if articleAuthorID != 0 && articleAuthorID != comment.UserID {
			userIDs = append(userIDs, articleAuthorID)
		}
		users, err = h.userClient.MapAccounts(ctx, userIDs)
		if err != nil {
			return err
		}
	}
	articleAuthorID := int64(0)
	if comment.Article != nil {
		articleAuthorID = comment.Article.AuthorID
	}
	if comment.Article != nil {
		if author := users[articleAuthorID]; author != nil {
			comment.Article.AuthorName = author.Name
			comment.Article.AuthorNickname = author.Nickname
		}
	}
	if actor := users[comment.UserID]; actor != nil {
		comment.UserName = actor.Name
		comment.UserNickname = actor.Nickname
	}
	articleData := templatedata.Article{}
	if comment.Article != nil {
		articleData = templatedata.Article{ID: comment.Article.ID, Title: comment.Article.Title, Author: templatedata.User{ID: comment.Article.AuthorID, Name: comment.Article.AuthorName, Nickname: comment.Article.AuthorNickname}}
	}
	commentData := templatedata.Comment{
		ID: comment.ID, ArticleID: comment.ArticleID, Content: comment.Content,
		User:      templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname},
		ReplyUser: templatedata.User{ID: comment.ReplyUserID, Name: comment.ReplyUserName},
		Article:   articleData,
	}
	actorData := templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname}
	recipients := make([]*model.NotificationRecipient, 0, len(mentioned))
	for userID := range mentioned {
		if userID != comment.UserID {
			recipients = append(recipients, &model.NotificationRecipient{UserID: userID})
		}
	}
	businessKey := fmt.Sprintf("content:comment-mention:%d", comment.ID)
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{EventID: event.GetEventId(), NotificationType: notifyenum.NotificationTypeContentCommentMention, ActorUserID: new(comment.UserID), BusinessKey: &businessKey, Language: notifyenum.LanguageZhCN, Channels: []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation}, TemplateData: templatedata.CommentMention{Comment: commentData, Actor: actorData}, Recipients: recipients})
}
