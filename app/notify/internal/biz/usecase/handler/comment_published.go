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

type CommentPublishedHandler struct {
	userClient    contractrpc.UserAccountRepo
	contentClient contractrpc.ContentClient
	notifyUsecase *usecase.NotifyUsecase
}

func NewCommentPublishedHandler(
	userClient contractrpc.UserAccountRepo,
	contentClient contractrpc.ContentClient,
	notifyUsecase *usecase.NotifyUsecase,
) *CommentPublishedHandler {
	return &CommentPublishedHandler{
		userClient:    userClient,
		contentClient: contentClient,
		notifyUsecase: notifyUsecase,
	}
}

func (h *CommentPublishedHandler) Templates() []*model.NotificationTemplateDefinition {
	return []*model.NotificationTemplateDefinition{{NotificationType: notifyenum.NotificationTypeContentCommentPublish, Channel: notifyenum.NotificationChannelStation, Language: notifyenum.LanguageZhCN, Enabled: true, StationTemplate: &model.NotificationStationTemplateDefinition{TitleTemplate: notifytemplate.MustReadTemplate("station/comment_published.zh_CN.title.txt"), ContentTemplate: notifytemplate.MustReadTemplate("station/comment_published.zh_CN.content.txt")}}}
}

func (h *CommentPublishedHandler) Handle(ctx context.Context, req *model.Event) error {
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
	payload := event.GetCommentPublished()
	if payload == nil {
		return errors.New("comment published payload is required")
	}
	if payload.GetCommentId() == 0 || h.contentClient == nil {
		return nil
	}
	commentResp, err := h.contentClient.GetComment(ctx, payload.GetCommentId())
	if err != nil {
		return err
	}
	comment := commentResp
	if comment != nil {
		userIDs := []int64{comment.UserID, comment.ReplyUserID}
		if comment.Article != nil {
			userIDs = append(userIDs, comment.Article.AuthorID)
		}
		users := map[int64]*model.UserAccount{}
		if h.userClient != nil {
			users, err = h.userClient.MapAccounts(ctx, userIDs)
			if err != nil {
				return err
			}
		}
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
			commentData.Article = templatedata.Article{
				ID: comment.Article.ID, Title: comment.Article.Title,
				Author: templatedata.User{ID: comment.Article.AuthorID, Name: comment.Article.AuthorName, Nickname: comment.Article.AuthorNickname},
			}
		}
	}
	templateData := templatedata.CommentPublished{
		Comment: commentData,
	}
	recipients := make([]*model.NotificationRecipient, 0, 1)
	if comment != nil && comment.ReplyUserID != 0 && comment.ReplyUserID != comment.UserID {
		recipients = append(recipients, &model.NotificationRecipient{
			UserID: comment.ReplyUserID,
		})
	} else if comment != nil && comment.Article != nil && comment.Article.AuthorID != 0 && comment.Article.AuthorID != comment.UserID {
		recipients = append(recipients, &model.NotificationRecipient{
			UserID: comment.Article.AuthorID,
		})
	}
	return h.notifyUsecase.Send(ctx, &usecase.NotifySendReq{
		EventID:          event.GetEventId(),
		NotificationType: notifyenum.NotificationTypeContentCommentPublish,
		ActorUserID:      new(comment.UserID),
		BusinessKey:      new(fmt.Sprintf("content:comment-published:%d", comment.ID)),
		Language:         notifyenum.LanguageZhCN,
		Channels:         []notifyenum.NotificationChannel{notifyenum.NotificationChannelStation},
		TemplateData:     templateData,
		Recipients:       recipients,
	})
}
