package usecase

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	bbscontentv1enum "common/proto/gen/bff_bbs/content/enum/v1"
	bbscontentv1 "common/proto/gen/bff_bbs/content/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

type ContentTagUsecase struct {
	contentTagClient contractrpc.ContentTagClient
}

func NewContentTagUsecase(
	contentTagClient contractrpc.ContentTagClient,
) *ContentTagUsecase {
	return &ContentTagUsecase{
		contentTagClient: contentTagClient,
	}
}

type ContentTagSave struct {
	Code        string
	Name        string
	Description *string
	DomainID    *int64
	Status      *bbscontentv1enum.TagStatus
	Icon        *string
	Sort        int32
}

type CreateTagReq struct {
	UserID int64
	Tag    *ContentTagSave
}

func (u *ContentTagUsecase) CreateTag(ctx context.Context, req *CreateTagReq) (*contractrpc.Tag, error) {
	if req == nil || req.Tag == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
	}
	var status *int32
	if req.Tag.Status != nil {
		status = new(int32(*req.Tag.Status))
	}
	resp, err := u.contentTagClient.CreateTag(ctx, &contractrpc.CreateTagReq{
		UserID: req.UserID,
		Tag: &contractrpc.TagSave{
			Code:        req.Tag.Code,
			Name:        req.Tag.Name,
			Description: req.Tag.Description,
			DomainID:    req.Tag.DomainID,
			Status:      status,
			Icon:        req.Tag.Icon,
			Sort:        req.Tag.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type UpdateTagReq struct {
	UserID int64
	TagID  int64
	Tag    *ContentTagSave
}

func (u *ContentTagUsecase) UpdateTag(ctx context.Context, req *UpdateTagReq) (*contractrpc.Tag, error) {
	if req == nil || req.Tag == nil || req.TagID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
	}
	var status *int32
	if req.Tag.Status != nil {
		status = new(int32(*req.Tag.Status))
	}
	resp, err := u.contentTagClient.UpdateTag(ctx, &contractrpc.UpdateTagReq{
		UserID: req.UserID,
		TagID:  req.TagID,
		Tag: &contractrpc.TagSave{
			Code:        req.Tag.Code,
			Name:        req.Tag.Name,
			Description: req.Tag.Description,
			DomainID:    req.Tag.DomainID,
			Status:      status,
			Icon:        req.Tag.Icon,
			Sort:        req.Tag.Sort,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type ListTagsReq struct {
	Page  *commonmodel.PageReq
	Query *bbscontentv1.ListTags_Req_TagQuery
}

type ListTagsResp struct {
	Page *commonmodel.PageResp
	Rows []*contractrpc.Tag
}

func (u *ContentTagUsecase) ListTags(ctx context.Context, req *ListTagsReq) (*ListTagsResp, error) {
	if req == nil {
		req = &ListTagsReq{}
	}
	var page *commonmodel.PageReq
	if req.Page != nil {
		page = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	query := &contractrpc.TagQuery{}
	if req.Query != nil {
		query.IDs = req.Query.GetIds()
		query.Code = req.Query.Code
		query.Name = req.Query.Name
		query.Names = req.Query.GetNames()
		query.Description = req.Query.Description
		query.DomainID = req.Query.DomainId
		if req.Query.Status != nil {
			query.Status = new(int32(req.Query.GetStatus()))
		}
	}
	if query.Status == nil {
		query.Status = new(int32(bbscontentv1enum.TagStatus_TAG_STATUS_ENABLED))
	}
	resp, err := u.contentTagClient.ListTags(ctx, &contractrpc.ListTagsReq{
		Page:  page,
		Query: query,
	})
	if err != nil {
		return nil, err
	}
	return &ListTagsResp{
		Page: resp.Page,
		Rows: resp.Rows,
	}, nil
}

type BindArticleTagsReq struct {
	UserID    int64
	ArticleID int64
	TagIDs    []int64
}

func (u *ContentTagUsecase) BindArticleTags(ctx context.Context, req *BindArticleTagsReq) error {
	if req == nil || req.ArticleID <= 0 || len(req.TagIDs) == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
	}
	return u.contentTagClient.BindArticleTags(ctx, &contractrpc.BindArticleTagsReq{
		UserID:    req.UserID,
		ArticleID: req.ArticleID,
		TagIDs:    req.TagIDs,
	})
}

type UnbindArticleTagsReq struct {
	UserID    int64
	ArticleID int64
	TagIDs    []int64
}

func (u *ContentTagUsecase) UnbindArticleTags(ctx context.Context, req *UnbindArticleTagsReq) error {
	if req == nil || req.ArticleID <= 0 || len(req.TagIDs) == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
	}
	return u.contentTagClient.UnbindArticleTags(ctx, &contractrpc.UnbindArticleTagsReq{
		UserID:    req.UserID,
		ArticleID: req.ArticleID,
		TagIDs:    req.TagIDs,
	})
}

type ListArticleTagsReq struct {
	ArticleID int64
}

func (u *ContentTagUsecase) ListArticleTags(ctx context.Context, req *ListArticleTagsReq) ([]*contractrpc.Tag, error) {
	if req == nil || req.ArticleID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_INVALID)
	}
	resp, err := u.contentTagClient.ListArticleTags(ctx, &contractrpc.ListArticleTagsReq{
		ArticleID: req.ArticleID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}
