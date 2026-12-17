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

type CommentLikedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewCommentLikedHandler(
	userClient contractrpc.UserAccountRepo,
	contentClient contractrpc.ContentClient,
	notifyUsecase *usecase.NotifyUsecase,
) *CommentLikedHandler {
	return &CommentLikedHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *CommentLikedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentCommentLike, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/comment_liked.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/comment_liked.zh_CN.content.txt")}}}
}

func (h *CommentLikedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetCommentLiked()
	if payload == nil {
		return errors.New("comment liked payload is required")
	}
	if payload.GetCommentId() == 0 || h.contentClient == nil {
		return nil
	}
	commentResp, err := h.contentClient.GetComment(ctx, payload.GetCommentId())
	if err != nil {
		return err
	}
	comment := commentResp
	userIDs := []int64{payload.GetSenderId()}
	if comment != nil {
		userIDs = append(userIDs, comment.UserID, comment.ReplyUserID)
		if comment.Article != nil {
			userIDs = append(userIDs, comment.Article.AuthorID)
		}
	}
	users := map[int64]*model.UserAccount{}
	if h.userClient != nil {
		users, err = h.userClient.MapAccounts(ctx, userIDs)
		if err != nil {
			return err
		}
	}
	if comment != nil {
		if user := users[comment.UserID]; user != nil {
			comment.UserName = user.Name
			comment.UserNickname = user.Nickname
		}
		if replyUser := users[comment.ReplyUserID]; replyUser != nil {
			comment.ReplyUserName = replyUser.Name
		}
		if comment.Article != nil {
			if author := users[comment.Article.AuthorID]; author != nil {
				comment.Article.AuthorName = author.Name
				comment.Article.AuthorNickname = author.Nickname
			}
		}
	}
	commentData := templatedata.Comment{}
	if comment != nil {
		commentData = templatedata.Comment{
			ID: comment.ID, ArticleID: comment.ArticleID, Content: comment.Content,
			User:      templatedata.User{ID: comment.UserID, Name: comment.UserName, Nickname: comment.UserNickname},
			ReplyUser: templatedata.User{ID: comment.ReplyUserID, Name: comment.ReplyUserName},
		}
		if comment.Article != nil {
			commentData.Article = templatedata.Article{ID: comment.Article.ID, Title: comment.Article.Title, Author: templatedata.User{ID: comment.Article.AuthorID, Name: comment.Article.AuthorName, Nickname: comment.Article.AuthorNickname}}
		}
	}
	actorData := templatedata.User{ID: payload.GetSenderId()}
	if actor := users[payload.GetSenderId()]; actor != nil {
		actorData.ID, actorData.Name, actorData.Nickname = actor.ID, actor.Name, actor.Nickname
		if actorData.ID == 0 {
			actorData.ID = payload.GetSenderId()
		}
	}
	templateData := templatedata.CommentLiked{Comment: commentData, Actor: actorData}
	recipients := make([]*model.NotificationRecipient, 0, 1)
	if comment != nil && comment.UserID != 0 && comment.UserID != payload.GetSenderId() {
		recipients = append(recipients, &model.NotificationRecipient{
			UserID: comment.UserID,
		})
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeContentCommentLike,
		ActorUserID:      new(payload.GetSenderId()),
		BusinessKey:      new(fmt.Sprintf("content:comment-liked:%d:%d", payload.GetCommentId(), payload.GetSenderId())),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients:       recipients,
	})
}
