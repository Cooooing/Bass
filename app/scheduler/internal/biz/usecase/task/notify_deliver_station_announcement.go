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

type NotifyDeliverStationAnnouncement struct {
	notifyClient *rpc.NotifyClient
}

func NewNotifyDeliverStationAnnouncement(notifyClient *rpc.NotifyClient) *NotifyDeliverStationAnnouncement {
	return &NotifyDeliverStationAnnouncement{notifyClient: notifyClient}
}

func (*NotifyDeliverStationAnnouncement) HandlerName() schedulerenum.TaskHandlerName {
	return schedulerenum.TaskHandlerNameNotifyDeliverStationAnnouncement
}

func (*NotifyDeliverStationAnnouncement) Title() string { return "站内信公告投递" }

func (*NotifyDeliverStationAnnouncement) Description() string {
	return "调用 Notify 将站内信公告的收件人事件写入 Outbox。"
}

func (*NotifyDeliverStationAnnouncement) DefaultScheduledTasks() []*usecase.DefaultScheduledTask {
	return nil
}

func (*NotifyDeliverStationAnnouncement) DefaultDelayedTasks() []*usecase.DefaultDelayedTask {
	return []*usecase.DefaultDelayedTask{{Title: "站内信公告投递", Description: "按站内信公告批次读取受众并写入 Outbox。", Enabled: true, Timeout: 4 * time.Hour, MaxAttempts: 1, MisfirePolicy: schedulerenum.TaskMisfirePolicyExecuteAll}}
}

func (t *NotifyDeliverStationAnnouncement) Execute(ctx context.Context, execution usecase.Execution) (*usecase.Result, error) {
	payload := &schedulerv1.DeliverStationAnnouncementTaskPayload{}
	if err := commonscheduler.UnmarshalPayload(execution.Payload, payload); err != nil {
		return nil, err
	}
	if payload.GetStationAnnouncementId() <= 0 {
		return nil, fmt.Errorf("invalid notification announcement payload")
	}
	_, err := t.notifyClient.StationAnnouncement.DeliverStationAnnouncement(ctx, &notifyv1.DeliverStationAnnouncement_Req{StationAnnouncementId: payload.GetStationAnnouncementId()})
	if err != nil {
		return nil, err
	}
	return &usecase.Result{Summary: fmt.Sprintf("station_announcement_id=%d", payload.GetStationAnnouncementId())}, nil
}
