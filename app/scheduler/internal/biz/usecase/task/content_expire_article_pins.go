package task

import (
	"common/pkg/client/rpc"
	commonscheduler "common/pkg/scheduler"
	contentv1 "common/proto/gen/content/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"
	"context"
	"fmt"
	"time"

	"scheduler/internal/biz/usecase"

	schedulerenum "scheduler/internal/enum"
)

// ContentExpireArticlePins 仅在审计版本仍为最新时结束个人置顶。
type ContentExpireArticlePins struct{ contentClient *rpc.ContentClient }

func NewContentExpireArticlePins(contentClient *rpc.ContentClient) *ContentExpireArticlePins {
	return &ContentExpireArticlePins{contentClient: contentClient}
}
func (*ContentExpireArticlePins) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameContentExpireArticlePins
}
func (*ContentExpireArticlePins) Title() string { return "个人文章置顶到期" }
func (*ContentExpireArticlePins) Description() string {
	return "按置顶审计版本结束到期个人文章置顶。"
}
func (*ContentExpireArticlePins) DefaultScheduledTasks() []*usecase.DefaultScheduledTask { return nil }
func (t *ContentExpireArticlePins) DefaultDelayedTasks() []*usecase.DefaultDelayedTask {
	return []*usecase.DefaultDelayedTask{{Title: t.Title(), Description: t.Description(), Enabled: true, Timeout: 30 * time.Second, MaxAttempts: 3, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteAll}}
}
func (t *ContentExpireArticlePins) Execute(ctx context.Context, execution usecase.Execution) (*usecase.Result, error) {
	payload := &schedulerv1.ExpireArticlePinTaskPayload{}
	if err := commonscheduler.UnmarshalPayload(execution.Payload, payload); err != nil {
		return nil, err
	}
	if payload.GetArticleId() <= 0 || payload.GetPinVersion() <= 0 {
		return nil, fmt.Errorf("invalid content article pin expiry payload")
	}
	if _, err := t.contentClient.ArticlePin.ExpireAuthorArticlePin(ctx, &contentv1.ExpireAuthorArticlePin_Req{ArticleId: payload.GetArticleId(), Version: payload.GetPinVersion()}); err != nil {
		return nil, err
	}
	return &usecase.Result{Summary: fmt.Sprintf("article_id=%d", payload.GetArticleId())}, nil
}
