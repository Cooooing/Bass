package task

import (
	"context"
	"fmt"
	"time"

	"scheduler/internal/biz/usecase"

	"common/pkg/client/rpc"
	commonscheduler "common/pkg/scheduler"
	notifyv1 "common/proto/gen/notify/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"

	schedulerenum "scheduler/internal/enum"
)

type NotifyDeliverEmailAnnouncement struct {
	notifyClient *rpc.NotifyClient
}

func NewNotifyDeliverEmailAnnouncement(notifyClient *rpc.NotifyClient) *NotifyDeliverEmailAnnouncement {
	return &NotifyDeliverEmailAnnouncement{notifyClient: notifyClient}
}

func (*NotifyDeliverEmailAnnouncement) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameNotifyDeliverEmailAnnouncement
}

func (*NotifyDeliverEmailAnnouncement) Title() string { return "邮件公告投递" }

func (*NotifyDeliverEmailAnnouncement) Description() string {
	return "调用 Notify 将邮件公告的收件人事件写入 Outbox。"
}

func (*NotifyDeliverEmailAnnouncement) DefaultScheduledTasks() []*usecase.DefaultScheduledTask {
	return nil
}

func (*NotifyDeliverEmailAnnouncement) DefaultDelayedTasks() []*usecase.DefaultDelayedTask {
	return []*usecase.DefaultDelayedTask{{Title: "邮件公告投递", Description: "按邮件公告批次读取受众并写入 Outbox。", Enabled: true, Timeout: 4 * time.Hour, MaxAttempts: 1, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteAll}}
}

func (t *NotifyDeliverEmailAnnouncement) Execute(ctx context.Context, execution usecase.Execution) (*usecase.Result, error) {
	payload := &schedulerv1.DeliverEmailAnnouncementTaskPayload{}
	if err := commonscheduler.UnmarshalPayload(execution.Payload, payload); err != nil {
		return nil, err
	}
	if payload.GetEmailAnnouncementId() <= 0 {
		return nil, fmt.Errorf("invalid notification email announcement payload")
	}
	_, err := t.notifyClient.EmailAnnouncement.DeliverEmailAnnouncement(ctx, &notifyv1.DeliverEmailAnnouncement_Req{EmailAnnouncementId: payload.GetEmailAnnouncementId()})
	if err != nil {
		return nil, err
	}
	return &usecase.Result{Summary: fmt.Sprintf("email_announcement_id=%d", payload.GetEmailAnnouncementId())}, nil
}
