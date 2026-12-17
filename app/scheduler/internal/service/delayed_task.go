package service

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	schedulerv1enum "common/proto/gen/scheduler/enum/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"
	"context"
	"encoding/json"
	"strings"
	"time"

	"scheduler/internal/biz/model"
	"scheduler/internal/biz/usecase"
	schedulerenum "scheduler/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SchedulerDelayedTaskService struct {
	schedulerv1.UnimplementedSchedulerDelayedTaskServiceServer
	usecase *usecase.DelayedTaskUsecase
}

func NewSchedulerDelayedTaskService(
	usecase *usecase.DelayedTaskUsecase,
) *SchedulerDelayedTaskService {
	return &SchedulerDelayedTaskService{
		usecase: usecase,
	}
}

func (s *SchedulerDelayedTaskService) RegisterGrpc(gs *grpc.Server) {
	schedulerv1.RegisterSchedulerDelayedTaskServiceServer(gs, s)
}

func (s *SchedulerDelayedTaskService) RegisterHTTP(hs *http.Server) {
}

func (s *SchedulerDelayedTaskService) UpsertSchedulerDelayedTask(ctx context.Context, req *schedulerv1.UpsertSchedulerDelayedTask_Req) (*schedulerv1.UpsertSchedulerDelayedTask_Resp, error) {
	if req == nil || strings.TrimSpace(req.GetTitle()) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
	if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	misfirePolicy, ok := schedulerenum.TaskMisfirePolicyMap.ToEnum(req.GetMisfirePolicy())
	if req.GetMisfirePolicy() != schedulerv1enum.SchedulerTaskMisfirePolicy_SCHEDULER_TASK_MISFIRE_POLICY_UNSPECIFIED && !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var staleAfter *time.Duration
	if req.StaleAfterSeconds != nil {
		staleAfter = new(time.Duration)
		*staleAfter = time.Duration(req.GetStaleAfterSeconds()) * time.Second
	}
	row, err := s.usecase.Upsert(ctx, &model.DelayedTask{
		ID:            req.GetId(),
		HandlerName:   handlerName,
		Title:         req.GetTitle(),
		Description:   req.GetDescription(),
		Enabled:       req.GetEnabled(),
		Timeout:       time.Duration(req.GetTimeoutSeconds()) * time.Second,
		StaleAfter:    staleAfter,
		MaxAttempts:   req.GetMaxAttempts(),
		MisfirePolicy: misfirePolicy,
		UpdatedByID:   req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.DelayedTask{
		Id:             row.ID,
		HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
		Title:          row.Title,
		Description:    row.Description,
		Enabled:        row.Enabled,
		TimeoutSeconds: row.TimeoutSeconds(),
		MaxAttempts:    row.MaxAttempts,
		MisfirePolicy:  schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy),
		UpdatedById:    row.UpdatedByID,
	}
	if row.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return &schedulerv1.UpsertSchedulerDelayedTask_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerDelayedTaskService) GetSchedulerDelayedTask(ctx context.Context, req *schedulerv1.GetSchedulerDelayedTask_Req) (*schedulerv1.GetSchedulerDelayedTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	getReq := &usecase.DelayedTaskGetReq{ID: req.GetId()}
	if req.GetId() == 0 {
		handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
		if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		getReq.HandlerName = handlerName
	}
	row, err := s.usecase.Get(ctx, getReq)
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.DelayedTask{
		Id:             row.ID,
		HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
		Title:          row.Title,
		Description:    row.Description,
		Enabled:        row.Enabled,
		TimeoutSeconds: row.TimeoutSeconds(),
		MaxAttempts:    row.MaxAttempts,
		MisfirePolicy:  schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy),
		UpdatedById:    row.UpdatedByID,
	}
	if row.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return &schedulerv1.GetSchedulerDelayedTask_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerDelayedTaskService) PageSchedulerDelayedTasks(ctx context.Context, req *schedulerv1.PageSchedulerDelayedTasks_Req) (*schedulerv1.PageSchedulerDelayedTasks_Resp, error) {
	query := &usecase.DelayedTaskPageReq{}
	if req != nil {
		query.Page = commonmodel.PageReqFromProto(req.GetPage())
		if req.GetQuery() != nil {
			query.IDs = req.GetQuery().GetIds()
			if req.GetQuery().HandlerName != nil && req.GetQuery().GetHandlerName() != schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED {
				handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetQuery().GetHandlerName())
				if !ok {
					return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
				}
				query.HandlerName = &handlerName
			}
			query.Title = req.GetQuery().Title
			query.Enabled = req.GetQuery().Enabled
		}
	}
	resp, err := s.usecase.Page(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([]*schedulerv1.DelayedTask, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		item := &schedulerv1.DelayedTask{
			Id:             row.ID,
			HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:          row.Title,
			Description:    row.Description,
			Enabled:        row.Enabled,
			TimeoutSeconds: row.TimeoutSeconds(),
			MaxAttempts:    row.MaxAttempts,
			MisfirePolicy:  schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy),
			UpdatedById:    row.UpdatedByID,
		}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		rows = append(rows, item)
	}
	return &schedulerv1.PageSchedulerDelayedTasks_Resp{
		Page: resp.Page.ToProto(),
		Rows: rows,
	}, nil
}

func (s *SchedulerDelayedTaskService) ListSchedulerDelayedTaskVersions(ctx context.Context, req *schedulerv1.ListSchedulerDelayedTaskVersions_Req) (*schedulerv1.ListSchedulerDelayedTaskVersions_Resp, error) {
	if req == nil || req.GetDelayedTaskId() <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	page, err := s.usecase.PageVersions(ctx, req.GetDelayedTaskId(), commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	resp := &schedulerv1.ListSchedulerDelayedTaskVersions_Resp{Page: page.Page.ToProto(), Rows: make([]*schedulerv1.DelayedTaskVersion, 0, len(page.Rows))}
	for _, row := range page.Rows {
		item := &schedulerv1.DelayedTaskVersion{Id: row.ID, DelayedTaskId: row.DelayedTaskID, Version: row.Version, HandlerName: schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName), Title: row.Title, Description: row.Description, Enabled: row.Enabled, TimeoutSeconds: row.TimeoutSeconds(), MaxAttempts: row.MaxAttempts, MisfirePolicy: schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy)}
		if stale := row.StaleAfterSeconds(); stale != nil {
			item.StaleAfterSeconds = stale
		}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		resp.Rows = append(resp.Rows, item)
	}
	return resp, nil
}

func (s *SchedulerDelayedTaskService) ListSchedulerAvailableDelayedTasks(
	ctx context.Context,
	req *schedulerv1.ListSchedulerAvailableDelayedTasks_Req,
) (*schedulerv1.ListSchedulerAvailableDelayedTasks_Resp, error) {
	keyword := ""
	if req.GetQuery() != nil {
		keyword = req.GetQuery().GetKeyword()
	}
	rows, err := s.usecase.ListAvailableTasks(ctx, keyword)
	if err != nil {
		return nil, err
	}
	replyRows := make([]*schedulerv1.ListSchedulerAvailableDelayedTasks_Resp_AvailableTask, 0, len(rows))
	for _, row := range rows {
		replyRows = append(replyRows, &schedulerv1.ListSchedulerAvailableDelayedTasks_Resp_AvailableTask{
			HandlerName: schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:       row.Title,
			Description: row.Description,
		})
	}
	return &schedulerv1.ListSchedulerAvailableDelayedTasks_Resp{
		Rows: replyRows,
	}, nil
}

func (s *SchedulerDelayedTaskService) ScheduleSchedulerDelayedTask(ctx context.Context, req *schedulerv1.ScheduleSchedulerDelayedTask_Req) (*schedulerv1.ScheduleSchedulerDelayedTask_Resp, error) {
	if req == nil || req.GetScheduledAt() == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
	if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if req.GetPayload() != "" && !json.Valid([]byte(req.GetPayload())) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := s.usecase.Schedule(ctx, &usecase.DelayedTaskScheduleReq{
		HandlerName:    handlerName,
		Payload:        req.GetPayload(),
		ScheduledAt:    req.GetScheduledAt().AsTime(),
		IdempotencyKey: req.GetIdempotencyKey(),
		BusinessKey:    req.GetBusinessKey(),
		OperatorID:     req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.DelayedTaskExecutionRecord{
		Id:                 row.ID,
		DelayedTaskId:      row.DelayedTaskID,
		DelayedTaskVersion: row.DelayedTaskVersion,
		IdempotencyKey:     row.IdempotencyKey,
		TriggerType:        schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
		ScheduleKey:        row.ScheduleKey,
		ScheduledAt:        timestamppb.New(row.ScheduledAt),
		Status:             schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
		Attempt:            row.Attempt,
		MaxAttempts:        row.MaxAttempts,
		TimeoutSeconds:     row.TimeoutSeconds(),
		WorkerId:           row.WorkerID,
		Payload:            row.Payload,
		LastError:          row.LastError,
		TraceId:            row.TraceID,
		OperatorId:         row.OperatorID,
		CanceledById:       row.CanceledByID,
	}
	if row.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return &schedulerv1.ScheduleSchedulerDelayedTask_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerDelayedTaskService) TriggerSchedulerDelayedTask(ctx context.Context, req *schedulerv1.TriggerSchedulerDelayedTask_Req) (*schedulerv1.TriggerSchedulerDelayedTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
	if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := s.usecase.Trigger(ctx, &usecase.DelayedTaskScheduleReq{
		HandlerName: handlerName,
		Payload:     req.GetPayload(),
		BusinessKey: req.GetBusinessKey(),
		OperatorID:  req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.DelayedTaskExecutionRecord{
		Id:                 row.ID,
		DelayedTaskId:      row.DelayedTaskID,
		DelayedTaskVersion: row.DelayedTaskVersion,
		IdempotencyKey:     row.IdempotencyKey,
		TriggerType:        schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
		ScheduleKey:        row.ScheduleKey,
		ScheduledAt:        timestamppb.New(row.ScheduledAt),
		Status:             schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
		Attempt:            row.Attempt,
		MaxAttempts:        row.MaxAttempts,
		TimeoutSeconds:     row.TimeoutSeconds(),
		WorkerId:           row.WorkerID,
		Payload:            row.Payload,
		LastError:          row.LastError,
		TraceId:            row.TraceID,
		OperatorId:         row.OperatorID,
		CanceledById:       row.CanceledByID,
	}
	return &schedulerv1.TriggerSchedulerDelayedTask_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerDelayedTaskService) CancelSchedulerDelayedTaskExecution(
	ctx context.Context,
	req *schedulerv1.CancelSchedulerDelayedTaskExecution_Req,
) (*schedulerv1.CancelSchedulerDelayedTaskExecution_Resp, error) {
	if req == nil || req.GetId() == 0 && req.GetIdempotencyKey() == "" && req.GetBusinessKey() == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := s.usecase.CancelExecution(ctx, &usecase.DelayedTaskCancelExecutionReq{
		ID:             req.GetId(),
		IdempotencyKey: req.GetIdempotencyKey(),
		BusinessKey:    req.GetBusinessKey(),
		OperatorID:     req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &schedulerv1.CancelSchedulerDelayedTaskExecution_Resp{}, nil
	}
	item := &schedulerv1.DelayedTaskExecutionRecord{
		Id:                 row.ID,
		DelayedTaskId:      row.DelayedTaskID,
		DelayedTaskVersion: row.DelayedTaskVersion,
		IdempotencyKey:     row.IdempotencyKey,
		TriggerType:        schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
		ScheduleKey:        row.ScheduleKey,
		ScheduledAt:        timestamppb.New(row.ScheduledAt),
		Status:             schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
		Attempt:            row.Attempt,
		MaxAttempts:        row.MaxAttempts,
		TimeoutSeconds:     row.TimeoutSeconds(),
		WorkerId:           row.WorkerID,
		Payload:            row.Payload,
		LastError:          row.LastError,
		TraceId:            row.TraceID,
		OperatorId:         row.OperatorID,
		CanceledById:       row.CanceledByID,
	}
	return &schedulerv1.CancelSchedulerDelayedTaskExecution_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerDelayedTaskService) PageSchedulerDelayedTaskExecutionRecords(
	ctx context.Context,
	req *schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Req,
) (*schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Resp, error) {
	query, err := s.delayedExecutionRecordPageRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := s.usecase.PageExecutionRecords(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([]*schedulerv1.DelayedTaskExecutionRecord, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		item := &schedulerv1.DelayedTaskExecutionRecord{
			Id:                 row.ID,
			DelayedTaskId:      row.DelayedTaskID,
			DelayedTaskVersion: row.DelayedTaskVersion,
			IdempotencyKey:     row.IdempotencyKey,
			TriggerType:        schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
			ScheduleKey:        row.ScheduleKey,
			ScheduledAt:        timestamppb.New(row.ScheduledAt),
			Status:             schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
			Attempt:            row.Attempt,
			MaxAttempts:        row.MaxAttempts,
			TimeoutSeconds:     row.TimeoutSeconds(),
			WorkerId:           row.WorkerID,
			Payload:            row.Payload,
			LastError:          row.LastError,
			TraceId:            row.TraceID,
			OperatorId:         row.OperatorID,
			CanceledById:       row.CanceledByID,
		}
		if row.Duration != nil {
			item.DurationMs = new(row.Duration.Milliseconds())
		}
		if row.StartedAt != nil {
			item.StartedAt = timestamppb.New(*row.StartedAt)
		}
		if row.FinishedAt != nil {
			item.FinishedAt = timestamppb.New(*row.FinishedAt)
		}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		rows = append(rows, item)
	}
	return &schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Resp{
		Page: resp.Page.ToProto(),
		Rows: rows,
	}, nil
}

// delayedExecutionRecordPageRequest maps this RPC's optional filters directly to the usecase query.
func (s *SchedulerDelayedTaskService) delayedExecutionRecordPageRequest(req *schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Req) (*usecase.DelayedTaskExecutionRecordPageReq, error) {
	query := &usecase.DelayedTaskExecutionRecordPageReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
	filter := req.GetQuery()
	if filter == nil {
		return query, nil
	}
	query.DelayedTaskID = filter.DelayedTaskId
	query.IdempotencyKey = filter.IdempotencyKey
	if value := filter.Status; value != nil && *value != schedulerv1enum.SchedulerTaskExecutionStatus_SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED {
		status, ok := schedulerenum.TaskExecutionStatusMap.ToEnum(*value)
		if !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		query.Status = &status
	}
	if value := filter.TriggerType; value != nil && *value != schedulerv1enum.SchedulerTaskTriggerType_SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED {
		triggerType, ok := schedulerenum.TaskTriggerTypeMap.ToEnum(*value)
		if !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		query.TriggerType = &triggerType
	}
	if value := filter.GetScheduledAtRange().GetStart(); value != nil {
		start := value.AsTime()
		query.ScheduledAtFrom = &start
	}
	if value := filter.GetScheduledAtRange().GetEnd(); value != nil {
		end := value.AsTime()
		query.ScheduledAtTo = &end
	}
	if value := filter.GetStartedAtRange().GetStart(); value != nil {
		start := value.AsTime()
		query.StartedAtFrom = &start
	}
	if value := filter.GetStartedAtRange().GetEnd(); value != nil {
		end := value.AsTime()
		query.StartedAtTo = &end
	}
	if value := filter.GetFinishedAtRange().GetStart(); value != nil {
		start := value.AsTime()
		query.FinishedAtFrom = &start
	}
	if value := filter.GetFinishedAtRange().GetEnd(); value != nil {
		end := value.AsTime()
		query.FinishedAtTo = &end
	}
	if value := filter.GetDurationMsRange(); value != nil {
		query.DurationMsFrom = value.Start
		query.DurationMsTo = value.End
	}
	return query, nil
}
