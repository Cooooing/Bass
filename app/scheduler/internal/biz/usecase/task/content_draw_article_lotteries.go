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

	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentDrawArticleLotteries struct {
	contentClient *rpc.ContentClient
}

func NewContentDrawArticleLotteries(contentClient *rpc.ContentClient) *ContentDrawArticleLotteries {
	return &ContentDrawArticleLotteries{contentClient: contentClient}
}

func (*ContentDrawArticleLotteries) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameContentDrawArticleLotteries
}

func (*ContentDrawArticleLotteries) Title() string { return "文章抽奖开奖" }

func (*ContentDrawArticleLotteries) Description() string {
	return "按延迟任务调用 Content 完成文章抽奖开奖。"
}

func (*ContentDrawArticleLotteries) DefaultScheduledTasks() []*usecase.DefaultScheduledTask {
	return nil
}

func (t *ContentDrawArticleLotteries) DefaultDelayedTasks() []*usecase.DefaultDelayedTask {
	return []*usecase.DefaultDelayedTask{{Title: t.Title(), Description: t.Description(), Enabled: true, Timeout: 30 * time.Second, MaxAttempts: 3, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteAll}}
}

func (t *ContentDrawArticleLotteries) Execute(ctx context.Context, execution usecase.Execution) (*usecase.Result, error) {
	data := &schedulerv1.DrawArticleLotteryTaskPayload{}
	if err := commonscheduler.UnmarshalPayload(execution.Payload, data); err != nil {
		return nil, err
	}
	if data.GetArticleId() <= 0 || data.GetDrawAt() == nil || !data.GetDrawAt().IsValid() {
		return nil, fmt.Errorf("invalid content article lottery draw payload")
	}
	response, err := t.contentClient.Article.DrawArticleLottery(ctx, &contentv1.DrawArticleLottery_Req{ArticleId: data.GetArticleId(), DrawAt: timestamppb.New(data.GetDrawAt().AsTime())})
	if err != nil || response == nil {
		if err == nil {
			err = fmt.Errorf("article lottery draw returned an empty response")
		}
		return nil, err
	}
	return &usecase.Result{Summary: fmt.Sprintf("article_id=%d", data.GetArticleId())}, nil
}
