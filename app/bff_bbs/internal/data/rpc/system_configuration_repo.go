package rpc

import (
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	contentv1 "common/proto/gen/content/v1"
)

// SystemConfigurationClient 读取内容服务提供的通用业务配置。
type SystemConfigurationClient struct {
	contentClient *rpc.ContentClient
}

func NewSystemConfigurationClient(contentClient *rpc.ContentClient) contractrpc.SystemConfigurationClient {
	return &SystemConfigurationClient{contentClient: contentClient}
}

func (r *SystemConfigurationClient) GetBusinessConfiguration(ctx context.Context) (*contractrpc.BusinessConfiguration, error) {
	response, err := r.contentClient.SystemConfiguration.GetBusinessConfiguration(ctx, &contentv1.GetBusinessConfiguration_Req{})
	if err != nil {
		return nil, err
	}
	result := &contractrpc.BusinessConfiguration{Content: &contractrpc.ContentBusinessConfiguration{Article: &contractrpc.ArticleBusinessConfiguration{}, Comment: &contractrpc.CommentBusinessConfiguration{}}}
	content := response.GetContent()
	if content == nil {
		return result, nil
	}
	if article := content.GetArticle(); article != nil {
		result.Content.Article = &contractrpc.ArticleBusinessConfiguration{
			ThankPoints:          article.GetThankPoints(),
			RewardSetupPoints:    article.GetRewardSetupPoints(),
			PinPoints:            article.GetPinPoints(),
			AuthorPinDefaultRank: article.GetAuthorPinDefaultRank(),
			PinTotalLimit:        article.GetPinTotalLimit(),
			PinDomainLimit:       article.GetPinDomainLimit(),
			PinTagLimit:          article.GetPinTagLimit(),
			AuthorPinLimit:       article.GetAuthorPinLimit(),
		}
		if article.GetPinDuration() != nil {
			result.Content.Article.PinDuration = article.GetPinDuration().AsDuration()
		}
		if article.GetPinMaxDuration() != nil {
			result.Content.Article.PinMaxDuration = article.GetPinMaxDuration().AsDuration()
		}
	}
	if comment := content.GetComment(); comment != nil {
		result.Content.Comment = &contractrpc.CommentBusinessConfiguration{ThankPoints: comment.GetThankPoints()}
	}
	return result, nil
}
