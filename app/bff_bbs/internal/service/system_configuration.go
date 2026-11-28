package service

import (
	bffbbsv1 "common/proto/gen/bff_bbs/v1"
	"context"

	"bff_bbs/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/durationpb"
)

// SystemConfigurationService 提供社区客户端的通用业务配置聚合。
type SystemConfigurationService struct {
	bffbbsv1.UnimplementedSystemConfigurationServiceServer
	configuration *usecase.SystemConfigurationUsecase
}

func NewSystemConfigurationService(configuration *usecase.SystemConfigurationUsecase) *SystemConfigurationService {
	return &SystemConfigurationService{configuration: configuration}
}

func (*SystemConfigurationService) RegisterGrpc(*grpc.Server) {}

func (s *SystemConfigurationService) RegisterHTTP(server *http.Server) {
	bffbbsv1.RegisterSystemConfigurationServiceHTTPServer(server, s)
}

func (s *SystemConfigurationService) GetBusinessConfiguration(ctx context.Context, _ *bffbbsv1.GetBusinessConfiguration_Req) (*bffbbsv1.GetBusinessConfiguration_Resp, error) {
	configuration, err := s.configuration.GetBusinessConfiguration(ctx)
	if err != nil {
		return nil, err
	}
	article := configuration.Content.Article
	comment := configuration.Content.Comment
	return &bffbbsv1.GetBusinessConfiguration_Resp{
		Content: &bffbbsv1.ContentBusinessConfiguration{
			Article: &bffbbsv1.ArticleBusinessConfiguration{
				ThankPoints:          article.ThankPoints,
				RewardSetupPoints:    article.RewardSetupPoints,
				PinPoints:            article.PinPoints,
				PinDuration:          durationpb.New(article.PinDuration),
				AuthorPinDefaultRank: article.AuthorPinDefaultRank,
				PinTotalLimit:        article.PinTotalLimit,
				PinDomainLimit:       article.PinDomainLimit,
				PinTagLimit:          article.PinTagLimit,
				AuthorPinLimit:       article.AuthorPinLimit,
				PinMaxDuration:       durationpb.New(article.PinMaxDuration),
			},
			Comment: &bffbbsv1.CommentBusinessConfiguration{ThankPoints: comment.ThankPoints},
		},
	}, nil
}
