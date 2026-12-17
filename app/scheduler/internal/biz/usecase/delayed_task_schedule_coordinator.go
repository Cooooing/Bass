package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	commonenum "common/pkg/enum"

	contractevent "scheduler/internal/biz/contract/event"
	contractrepository "scheduler/internal/biz/contract/repository"
	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"
)

type DelayedTaskScheduleCoordinator struct {
	executionRepo contractrepository.DelayedTaskExecutionRecordRepo
	scheduleRepo  contractevent.DelayedTaskScheduleRepo
}

func NewDelayedTaskScheduleCoordinator(
	executionRepo contractrepository.DelayedTaskExecutionRecordRepo,
	scheduleRepo contractevent.DelayedTaskScheduleRepo,
) *DelayedTaskScheduleCoordinator {
	return &DelayedTaskScheduleCoordinator{executionRepo: executionRepo, scheduleRepo: scheduleRepo}
}

func (u *DelayedTaskScheduleCoordinator) EnsureWindow(ctx context.Context) error {
	if err := u.scheduleRepo.Ensure(ctx); err != nil {
		return err
	}
	now := time.Now()
	windowStart := now.Add(-2 * time.Hour)
	windowEnd := now.Add(2 * time.Hour)
	windowReq := &contractrepository.DelayedTaskExecutionRecordGetReq{
		Status:          new(schedulerenum.TaskExecutionStatusPending),
		ScheduledAtFrom: &windowStart,
		ScheduledAtTo:   &windowEnd,
	}
	var scheduleErrors []error
	process := func(rows []*model.DelayedTaskExecutionRecord) {
		for _, record := range rows {
			if record == nil {
				continue
			}
			if scheduleErr := u.ScheduleRecord(ctx, record); scheduleErr != nil {
				scheduleErrors = append(scheduleErrors, fmt.Errorf("restore delayed execution %d to NATS: %w", record.ID, scheduleErr))
			}
		}
	}
	const pageSize = int64(1000)
	var afterScheduledAt *time.Time
	afterID := int64(0)
	for {
		window, pageErr := u.executionRepo.NextPage(ctx, &contractrepository.DelayedTaskExecutionRecordNextPageReq{
			Query: windowReq, AfterScheduledAt: afterScheduledAt, AfterID: afterID, Size: pageSize,
		})
		if pageErr != nil {
			return errors.Join(pageErr, errors.Join(scheduleErrors...))
		}
		if len(window) == 0 {
			break
		}
		process(window)
		last := window[len(window)-1]
		afterScheduledAt = &last.ScheduledAt
		afterID = last.ID
	}

	return errors.Join(scheduleErrors...)
}

func (u *DelayedTaskScheduleCoordinator) ScheduleRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) error {
	if record == nil {
		return nil
	}
	now := time.Now()
	if record.ScheduledAt.After(now.Add(2 * time.Hour)) {
		return nil
	}
	req := &contractevent.DelayedTaskScheduleReq{
		Record:  record,
		Subject: fmt.Sprintf("%s.%d", commonenum.SchedulerDelayedTaskScheduleSubjectPrefix, record.ID),
		Target:  commonenum.SchedulerDelayedTaskExecuteSubject,
	}
	if record.ScheduledAt.After(now) {
		return u.scheduleRepo.Schedule(ctx, req)
	}
	return u.scheduleRepo.Publish(ctx, req)
}
