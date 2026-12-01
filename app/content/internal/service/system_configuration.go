package service

import (
	contentv1 "common/proto/gen/content/v1"
	"context"

	"content/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/durationpb"
)

// SystemConfigurationService 提供内容领域的通用业务配置。
type SystemConfigurationService struct {
	contentv1.UnimplementedContentSystemConfigurationServiceServer
	configuration *usecase.SystemConfigurationUsecase
}

func NewSystemConfigurationService(configuration *usecase.SystemConfigurationUsecase) *SystemConfigurationService {
	return &SystemConfigurationService{configuration: configuration}
}

func (s *SystemConfigurationService) RegisterGrpc(server *grpc.Server) {
	contentv1.RegisterContentSystemConfigurationServiceServer(server, s)
}

func (*SystemConfigurationService) RegisterHTTP(*http.Server) {}

func (s *SystemConfigurationService) GetBusinessConfiguration(ctx context.Context, _ *contentv1.GetBusinessConfiguration_Req) (*contentv1.GetBusinessConfiguration_Resp, error) {
	configuration := s.configuration.GetBusinessConfiguration(ctx)
	article := configuration.Article
	comment := configuration.Comment
	return &contentv1.GetBusinessConfiguration_Resp{
		Content: &contentv1.ContentBusinessConfiguration{
			Article: &contentv1.ArticleBusinessConfiguration{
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
			Comment: &contentv1.CommentBusinessConfiguration{ThankPoints: comment.ThankPoints},
		},
	}, nil
}
