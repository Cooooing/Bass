package service

import (
	"context"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"

	"content/internal/biz/model"
	"content/internal/biz/usecase"
	"content/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ArticlePinService struct {
	contentv1.UnimplementedContentArticlePinServiceServer
	pins *usecase.ArticlePinUsecase
}

func NewArticlePinService(pins *usecase.ArticlePinUsecase) *ArticlePinService {
	return &ArticlePinService{pins: pins}
}
func (s *ArticlePinService) RegisterGrpc(server *grpc.Server) {
	contentv1.RegisterContentArticlePinServiceServer(server, s)
}
func (*ArticlePinService) RegisterHTTP(*http.Server) {}

func (s *ArticlePinService) CreateAuthorArticlePin(ctx context.Context, req *contentv1.CreateAuthorArticlePin_Req) (*contentv1.CreateAuthorArticlePin_Resp, error) {
	access, err := s.pinAccess(req.GetAccess())
	if err != nil {
		return nil, err
	}
	if req.GetDuration() == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	purchase, err := s.pins.CreateAuthor(ctx, access, req.GetArticleId(), req.GetDuration().AsDuration())
	if err != nil {
		return nil, err
	}
	article, err := s.pins.Current(ctx, req.GetArticleId())
	if err != nil {
		return nil, err
	}
	return &contentv1.CreateAuthorArticlePin_Resp{Pin: s.articlePinProto(article), PointsCost: purchase.PointsCost}, nil
}
func (s *ArticlePinService) CancelAuthorArticlePin(ctx context.Context, req *contentv1.CancelAuthorArticlePin_Req) (*contentv1.CancelAuthorArticlePin_Resp, error) {
	access, err := s.pinAccess(req.GetAccess())
	if err != nil {
		return nil, err
	}
	if err = s.pins.CancelAuthor(ctx, access, req.GetArticleId()); err != nil {
		return nil, err
	}
	return &contentv1.CancelAuthorArticlePin_Resp{}, nil
}
func (s *ArticlePinService) PagePinnedArticles(ctx context.Context, req *contentv1.PagePinnedArticles_Req) (*contentv1.PagePinnedArticles_Resp, error) {
	result, err := s.pins.PagePinned(ctx, &usecase.PagePinnedReq{TagID: req.TagId, DomainID: req.DomainId, Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	rows := make([]*contentv1.Article, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, s.articlePinArticle(row))
	}
	return &contentv1.PagePinnedArticles_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}
func (s *ArticlePinService) ExpireAuthorArticlePin(ctx context.Context, req *contentv1.ExpireAuthorArticlePin_Req) (*contentv1.ExpireAuthorArticlePin_Resp, error) {
	if err := s.pins.ExpireAuthor(ctx, req.GetArticleId(), req.GetVersion()); err != nil {
		return nil, err
	}
	return &contentv1.ExpireAuthorArticlePin_Resp{}, nil
}

func (*ArticlePinService) pinAccess(value *contentv1.ContentAccess) (*model.ContentAccess, error) {
	if value == nil || value.ActorUserId == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_UNAUTHORIZED)
	}
	scope, ok := enum.ContentAccessScopeMap.ToEnum(value.GetScope())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return (&model.ContentAccess{Scope: scope, ActorUserID: value.GetActorUserId()}).Normalize("")
}
func (s *ArticlePinService) articlePinArticle(row *model.Article) *contentv1.Article {
	if row == nil {
		return nil
	}
	return &contentv1.Article{Id: row.ID, Title: row.Title, Pin: s.articlePinProto(row)}
}
func (*ArticlePinService) articlePinProto(row *model.Article) *contentv1.ArticlePin {
	if row == nil || !row.IsPinned {
		return &contentv1.ArticlePin{}
	}
	value := &contentv1.ArticlePin{IsPinned: true, Rank: row.PinRank}
	if row.Pin != nil {
		if row.Pin.PinnedAt != nil {
			value.PinnedAt = timestamppb.New(*row.Pin.PinnedAt)
		}
		if row.Pin.Duration != nil {
			value.Duration = durationpb.New(*row.Pin.Duration)
		}
	}
	return value
}
func (*ArticlePinService) articlePinAudits(rows []*model.ArticlePinAudit) []*contentv1.ArticlePinAudit {
	result := make([]*contentv1.ArticlePinAudit, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		value := &contentv1.ArticlePinAudit{Id: row.ID, ArticleId: row.ArticleID, Version: row.Version, PinRank: row.PinRank, PointsCost: row.PointsCost, OperatorUserId: row.OperatorUserID, Reason: row.Reason}
		if row.PinnedAt != nil {
			value.PinnedAt = timestamppb.New(*row.PinnedAt)
		}
		if row.Duration != nil {
			value.Duration = durationpb.New(*row.Duration)
		}
		if row.CreatedAt != nil {
			value.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		result = append(result, value)
	}
	return result
}
