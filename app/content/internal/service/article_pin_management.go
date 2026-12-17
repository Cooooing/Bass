package service

import (
	"context"

	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"

	"content/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

type ArticlePinManagementService struct {
	contentv1.UnimplementedContentArticlePinManagementServiceServer
	pins              *usecase.ArticlePinUsecase
	articlePinService *ArticlePinService
}

func NewArticlePinManagementService(pins *usecase.ArticlePinUsecase, articlePinService *ArticlePinService) *ArticlePinManagementService {
	return &ArticlePinManagementService{pins: pins, articlePinService: articlePinService}
}

func (s *ArticlePinManagementService) RegisterGrpc(server *grpc.Server) {
	contentv1.RegisterContentArticlePinManagementServiceServer(server, s)
}

func (*ArticlePinManagementService) RegisterHTTP(*http.Server) {}

func (s *ArticlePinManagementService) CreateAdminArticlePin(ctx context.Context, req *contentv1.CreateAdminArticlePin_Req) (*contentv1.CreateAdminArticlePin_Resp, error) {
	err := s.pins.CreateAdmin(ctx, &usecase.ArticlePinReq{ArticleID: req.GetArticleId(), OperatorUserID: req.GetOperatorUserId(), Rank: req.GetRank(), Reason: req.Reason})
	if err != nil {
		return nil, err
	}
	article, err := s.pins.Current(ctx, req.GetArticleId())
	if err != nil {
		return nil, err
	}
	return &contentv1.CreateAdminArticlePin_Resp{Pin: s.articlePinService.articlePinProto(article)}, nil
}

func (s *ArticlePinManagementService) UpdateAdminArticlePinRank(ctx context.Context, req *contentv1.UpdateAdminArticlePinRank_Req) (*contentv1.UpdateAdminArticlePinRank_Resp, error) {
	err := s.pins.UpdateAdminRank(ctx, &usecase.ArticlePinReq{ArticleID: req.GetArticleId(), OperatorUserID: req.GetOperatorUserId(), Rank: req.GetRank(), Reason: req.Reason})
	if err != nil {
		return nil, err
	}
	article, err := s.pins.Current(ctx, req.GetArticleId())
	if err != nil {
		return nil, err
	}
	return &contentv1.UpdateAdminArticlePinRank_Resp{Pin: s.articlePinService.articlePinProto(article)}, nil
}

func (s *ArticlePinManagementService) CancelAdminArticlePin(ctx context.Context, req *contentv1.CancelAdminArticlePin_Req) (*contentv1.CancelAdminArticlePin_Resp, error) {
	err := s.pins.CancelAdmin(ctx, &usecase.ArticlePinReq{ArticleID: req.GetArticleId(), OperatorUserID: req.GetOperatorUserId(), Reason: req.Reason})
	return &contentv1.CancelAdminArticlePin_Resp{}, err
}

func (s *ArticlePinManagementService) PageArticlePinAudits(ctx context.Context, req *contentv1.PageArticlePinAudits_Req) (*contentv1.PageArticlePinAudits_Resp, error) {
	if req.GetArticleId() <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	rows, page, err := s.pins.PageAudits(ctx, req.GetArticleId(), commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	return &contentv1.PageArticlePinAudits_Resp{Rows: s.articlePinService.articlePinAudits(rows), Page: page.ToProto()}, nil
}

func (s *ArticlePinManagementService) PageAdminPinnedArticles(ctx context.Context, req *contentv1.PageAdminPinnedArticles_Req) (*contentv1.PageAdminPinnedArticles_Resp, error) {
	result, err := s.pins.PagePinned(ctx, &usecase.PagePinnedReq{TagID: req.TagId, DomainID: req.DomainId, Page: commonmodel.PageReqFromProto(req.GetPage()), IncludeUnavailable: req.GetIncludeUnavailable()})
	if err != nil {
		return nil, err
	}
	rows := make([]*contentv1.Article, 0, len(result.Rows))
	for _, row := range result.Rows {
		if row == nil {
			rows = append(rows, nil)
			continue
		}
		rows = append(rows, &contentv1.Article{Id: row.ID, Title: row.Title, Pin: s.articlePinService.articlePinProto(row)})
	}
	return &contentv1.PageAdminPinnedArticles_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}
