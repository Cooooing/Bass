package repo

import (
	"context"
	"time"
)

// BusinessConfiguration 是社区客户端可读取的业务配置聚合。
type BusinessConfiguration struct {
	Content *ContentBusinessConfiguration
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

type SystemConfigurationClient interface {
	GetBusinessConfiguration(ctx context.Context) (*BusinessConfiguration, error)
}
