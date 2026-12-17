package repository

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewArticleActionRecordRepo,
	NewArticleLotteryRepo,
	NewArticlePinAuditRepo,
	NewArticlePollRepo,
	NewArticleQARepo,
	NewArticleRepo,
	NewArticleViewRecordRepo,
	NewCommentActionRecordRepo,
	NewCommentRepo,
	NewContentModerationRecordRepo,
	NewDomainRepo,
	NewMoonbreezeRepo,
	NewOutboxEventRepo,
	NewPostgresArticleSearchRepo,
	NewPostscriptRepo,
	NewStatisticsRepo,
	NewTagRepo,
)
