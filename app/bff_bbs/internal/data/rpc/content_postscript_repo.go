package rpc

import (
	"common/pkg/client/rpc"
	"common/pkg/util"
	contentv1enum "common/proto/gen/content/enum/v1"
	contentv1 "common/proto/gen/content/v1"
	"context"
	"fmt"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
)

var _ contractrpc.ContentPostscriptClient = (*ContentPostscriptClient)(nil)

type ContentPostscriptClient struct {
	contentClient *rpc.ContentClient
}

func NewContentPostscriptClient(
	contentClient *rpc.ContentClient,
) contractrpc.ContentPostscriptClient {
	return &ContentPostscriptClient{
		contentClient: contentClient,
	}
}

func (r *ContentPostscriptClient) AddPostscript(ctx context.Context, req *contractrpc.AddPostscriptReq) (*model.ArticlePostscript, error) {
	reply, err := r.contentClient.Postscript.AddPostscript(ctx, &contentv1.AddPostscript_Req{
		ArticleId: req.ArticleID,
		Content:   req.Content,
		Access: &contentv1.ContentAccess{
			Scope:       contentv1enum.ContentAccessScope_CONTENT_ACCESS_SCOPE_AUTHOR,
			ActorUserId: new(req.UserID),
		},
	})
	if err != nil {
		return nil, err
	}
	item := reply.GetPostscript()
	return &model.ArticlePostscript{
		ID:            item.GetId(),
		ArticleID:     item.GetArticleId(),
		Content:       item.GetContent(),
		ContentRender: util.LuteEngine.MarkdownStr(fmt.Sprintf("article_postscript_%d", item.GetId()), item.GetContent()),
		Restriction:   int32(item.GetRestriction()),
		CreatedBy:     item.CreatedBy,
		UpdatedBy:     item.UpdatedBy,
		CreatedAt:     new(item.GetCreatedAt().AsTime()),
		UpdatedAt:     new(item.GetUpdatedAt().AsTime()),
	}, nil
}

func (r *ContentPostscriptClient) ListPostscripts(ctx context.Context, req *contractrpc.ListPostscriptsReq) ([]*model.ArticlePostscript, error) {
	access := &contentv1.ContentAccess{Scope: contentv1enum.ContentAccessScope_CONTENT_ACCESS_SCOPE_GUEST}
	if req.UserID > 0 {
		access.Scope = contentv1enum.ContentAccessScope_CONTENT_ACCESS_SCOPE_USER
		access.ActorUserId = new(req.UserID)
	}
	reply, err := r.contentClient.Postscript.ListPostscripts(ctx, &contentv1.ListPostscripts_Req{ArticleId: req.ArticleID, Access: access})
	if err != nil {
		return nil, err
	}
	rows := make([]*model.ArticlePostscript, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		rows = append(rows, &model.ArticlePostscript{
			ID:            item.GetId(),
			ArticleID:     item.GetArticleId(),
			Content:       item.GetContent(),
			ContentRender: util.LuteEngine.MarkdownStr(fmt.Sprintf("article_postscript_%d", item.GetId()), item.GetContent()),
			Restriction:   int32(item.GetRestriction()),
			CreatedBy:     item.CreatedBy,
			UpdatedBy:     item.UpdatedBy,
			CreatedAt:     new(item.GetCreatedAt().AsTime()),
			UpdatedAt:     new(item.GetUpdatedAt().AsTime()),
		})
	}
	return rows, nil
}
