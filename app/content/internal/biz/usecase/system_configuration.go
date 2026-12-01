package usecase

import (
	"context"
	"time"

	"content/internal/config"
)

// SystemConfigurationUsecase 提供内容领域可公开读取的业务配置快照。
type SystemConfigurationUsecase struct {
	business *config.Business
}

func NewSystemConfigurationUsecase(business *config.Business) *SystemConfigurationUsecase {
	return &SystemConfigurationUsecase{business: business}
}

type ContentBusinessConfiguration struct {
	Article *ArticleBusinessConfiguration
	Comment *CommentBusinessConfiguration
}

type ArticleBusinessConfiguration struct {
	ThankPoints          int64
	RewardSetupPoints    int64
	PinPoints            int64
	PinDuration          time.Duration
	AuthorPinDefaultRank int32
	PinTotalLimit        int32
	PinDomainLimit       int32
	PinTagLimit          int32
	AuthorPinLimit       int32
	PinMaxDuration       time.Duration
}

type CommentBusinessConfiguration struct {
	ThankPoints int64
}

func (u *SystemConfigurationUsecase) GetBusinessConfiguration(ctx context.Context) *ContentBusinessConfiguration {
	result := &ContentBusinessConfiguration{
		Article: &ArticleBusinessConfiguration{},
		Comment: &CommentBusinessConfiguration{},
	}
	if u.business == nil {
		return result
	}
	if article := u.business.GetArticle(); article != nil {
		result.Article = &ArticleBusinessConfiguration{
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
			result.Article.PinDuration = article.GetPinDuration().AsDuration()
		}
		if article.GetPinMaxDuration() != nil {
			result.Article.PinMaxDuration = article.GetPinMaxDuration().AsDuration()
		}
	}
	if comment := u.business.GetComment(); comment != nil {
		result.Comment = &CommentBusinessConfiguration{ThankPoints: comment.GetThankPoints()}
	}
	return result
}
