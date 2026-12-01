package usecase

import (
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
)

type ContentPostscriptUsecase struct {
	contentPostscriptClient contractrpc.ContentPostscriptClient
}

func NewContentPostscriptUsecase(
	contentPostscriptClient contractrpc.ContentPostscriptClient,
) *ContentPostscriptUsecase {
	return &ContentPostscriptUsecase{
		contentPostscriptClient: contentPostscriptClient,
	}
}

type AddPostscriptReq struct {
	UserID    int64
	ArticleID int64
	Content   string
}

type ListPostscriptsReq struct {
	ArticleID int64
	UserID    int64
}

func (u *ContentPostscriptUsecase) AddPostscript(ctx context.Context, req *AddPostscriptReq) (*model.ArticlePostscript, error) {
	resp, err := u.contentPostscriptClient.AddPostscript(ctx, &contractrpc.AddPostscriptReq{
		UserID:    req.UserID,
		ArticleID: req.ArticleID,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (u *ContentPostscriptUsecase) ListPostscripts(ctx context.Context, req *ListPostscriptsReq) ([]*model.ArticlePostscript, error) {
	resp, err := u.contentPostscriptClient.ListPostscripts(ctx, &contractrpc.ListPostscriptsReq{
		ArticleID: req.ArticleID,
		UserID:    req.UserID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}
