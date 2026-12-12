package service

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	schedulerv1enum "common/proto/gen/scheduler/enum/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"
	"time"

	"scheduler/internal/biz/usecase"
	schedulerenum "scheduler/internal/enum"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func executionStatusFilter(value *schedulerv1enum.SchedulerTaskExecutionStatus) (*schedulerenum.TaskExecutionStatus, error) {
	if value == nil || *value == schedulerv1enum.SchedulerTaskExecutionStatus_SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED {
		return nil, nil
	}
	status, ok := schedulerenum.TaskExecutionStatusMap.ToEnum(*value)
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &status, nil
}

func triggerTypeFilter(value *schedulerv1enum.SchedulerTaskTriggerType) (*schedulerenum.TaskTriggerType, error) {
	if value == nil || *value == schedulerv1enum.SchedulerTaskTriggerType_SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED {
		return nil, nil
	}
	triggerType, ok := schedulerenum.TaskTriggerTypeMap.ToEnum(*value)
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return &triggerType, nil
}

func timestampRange(startValue, endValue *timestamppb.Timestamp) (*time.Time, *time.Time) {
	var start, end *time.Time
	if startValue != nil {
		value := startValue.AsTime()
		start = &value
	}
	if endValue != nil {
		value := endValue.AsTime()
		end = &value
	}
	return start, end
}

func scheduledExecutionRecordPageQuery(req *schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Req) (*usecase.ScheduledTaskExecutionRecordPageReq, error) {
	query := &usecase.ScheduledTaskExecutionRecordPageReq{}
	if req == nil {
		return query, nil
	}
	query.Page = commonmodel.PageReqFromProto(req.GetPage())
	filter := req.GetQuery()
	if filter == nil {
		return query, nil
	}

	query.IDs = filter.GetIds()
	query.ScheduledTaskID = filter.ScheduledTaskId
	var err error
	query.Status, err = executionStatusFilter(filter.Status)
	if err != nil {
		return nil, err
	}
	query.TriggerType, err = triggerTypeFilter(filter.TriggerType)
	if err != nil {
		return nil, err
	}
	query.ScheduledAtFrom, query.ScheduledAtTo = timestampRange(filter.GetScheduledAtRange().GetStart(), filter.GetScheduledAtRange().GetEnd())
	query.StartedAtFrom, query.StartedAtTo = timestampRange(filter.GetStartedAtRange().GetStart(), filter.GetStartedAtRange().GetEnd())
	query.FinishedAtFrom, query.FinishedAtTo = timestampRange(filter.GetFinishedAtRange().GetStart(), filter.GetFinishedAtRange().GetEnd())
	if value := filter.GetDurationMsRange(); value != nil {
		query.DurationMsFrom = value.Start
		query.DurationMsTo = value.End
	}
	return query, nil
}

func delayedExecutionRecordPageQuery(req *schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Req) (*usecase.DelayedTaskExecutionRecordPageReq, error) {
	query := &usecase.DelayedTaskExecutionRecordPageReq{}
	if req == nil {
		return query, nil
	}
	query.Page = commonmodel.PageReqFromProto(req.GetPage())
	filter := req.GetQuery()
	if filter == nil {
		return query, nil
	}

	query.DelayedTaskID = filter.DelayedTaskId
	query.IdempotencyKey = filter.IdempotencyKey
	var err error
	query.Status, err = executionStatusFilter(filter.Status)
	if err != nil {
		return nil, err
	}
	query.TriggerType, err = triggerTypeFilter(filter.TriggerType)
	if err != nil {
		return nil, err
	}
	query.ScheduledAtFrom, query.ScheduledAtTo = timestampRange(filter.GetScheduledAtRange().GetStart(), filter.GetScheduledAtRange().GetEnd())
	query.StartedAtFrom, query.StartedAtTo = timestampRange(filter.GetStartedAtRange().GetStart(), filter.GetStartedAtRange().GetEnd())
	query.FinishedAtFrom, query.FinishedAtTo = timestampRange(filter.GetFinishedAtRange().GetStart(), filter.GetFinishedAtRange().GetEnd())
	if value := filter.GetDurationMsRange(); value != nil {
		query.DurationMsFrom = value.Start
		query.DurationMsTo = value.End
	}
	return query, nil
}
