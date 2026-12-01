package rpc

import (
	"common/pkg/client/rpc"
	"common/proto/gen/common/v1"
	contentv1 "common/proto/gen/content/v1"
	"context"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/biz/model"
)

var _ contractrpc.ContentClient = (*ContentClient)(nil)

type ContentClient struct {
	contentClient *rpc.ContentClient
}

func NewContentClient(
	contentClient *rpc.ContentClient,
) contractrpc.ContentClient {
	return &ContentClient{
		contentClient: contentClient,
	}
}

func (c *ContentClient) GetArticle(ctx context.Context, articleID int64) (*model.ContentArticle, error) {
	if articleID == 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Article.GetArticle(ctx, &contentv1.GetArticle_Req{
		ArticleId: articleID,
	})
	if err != nil {
		return nil, err
	}
	article := reply.GetArticle()
	if article == nil {
		return nil, nil
	}
	result := &model.ContentArticle{
		ID:       article.GetId(),
		Title:    article.GetTitle(),
		Content:  article.GetContent(),
		AuthorID: article.GetCreatedBy(),
	}
	return result, nil
}

func (c *ContentClient) GetPostscript(ctx context.Context, articleID, postscriptID int64) (*model.ContentPostscript, error) {
	if articleID <= 0 || postscriptID <= 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Postscript.ListPostscripts(ctx, &contentv1.ListPostscripts_Req{ArticleId: articleID})
	if err != nil {
		return nil, err
	}
	for _, postscript := range reply.GetRows() {
		if postscript.GetId() == postscriptID {
			return &model.ContentPostscript{ID: postscriptID, ArticleID: articleID, Content: postscript.GetContent(), UserID: postscript.GetCreatedBy()}, nil
		}
	}
	return nil, nil
}

func (c *ContentClient) GetComment(ctx context.Context, commentID int64) (*model.ContentComment, error) {
	if commentID == 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Comment.PageComments(ctx, &contentv1.PageComments_Req{
		Page: &common.PageReq{
			Page: 1,
			Size: 1,
		},
		Query: &contentv1.PageComments_Req_CommentQueryParams{
			CommentId: new(commentID),
		},
	})
	if err != nil {
		return nil, err
	}
	if len(reply.GetRows()) == 0 {
		return nil, nil
	}
	comment := reply.GetRows()[0]
	result := &model.ContentComment{
		ID:          comment.GetId(),
		ArticleID:   comment.GetArticleId(),
		Content:     comment.GetContent(),
		UserID:      comment.GetCreatedBy(),
		ReplyUserID: comment.GetReplyUserId(),
	}
	if result.ArticleID != 0 {
		articleResp, err := c.GetArticle(ctx, result.ArticleID)
		if err != nil {
			return nil, err
		}
		result.Article = articleResp
	}
	return result, nil
}

func (c *ContentClient) ListArticleWatchers(ctx context.Context, articleID int64) ([]int64, error) {
	if articleID <= 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Article.ListArticleWatchers(ctx, &contentv1.ListArticleWatchers_Req{ArticleId: articleID})
	if err != nil {
		return nil, err
	}
	return reply.GetUserIds(), nil
}

func (c *ContentClient) ListPollParticipants(ctx context.Context, articleID int64) ([]int64, error) {
	if articleID <= 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Article.ListArticlePollParticipants(ctx, &contentv1.ListArticlePollParticipants_Req{ArticleId: articleID})
	if err != nil {
		return nil, err
	}
	return reply.GetUserIds(), nil
}

func (c *ContentClient) ListLotteryParticipants(ctx context.Context, articleID int64) ([]int64, error) {
	if articleID <= 0 {
		return nil, nil
	}
	reply, err := c.contentClient.Article.ListArticleLotteryParticipants(ctx, &contentv1.ListArticleLotteryParticipants_Req{ArticleId: articleID})
	if err != nil {
		return nil, err
	}
	return reply.GetUserIds(), nil
}
