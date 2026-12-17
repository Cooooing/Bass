package service

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	schedulerv1enum "common/proto/gen/scheduler/enum/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"
	"context"
	"time"

	"scheduler/internal/biz/model"
	"scheduler/internal/biz/usecase"
	schedulerenum "scheduler/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SchedulerScheduledTaskService struct {
	schedulerv1.UnimplementedSchedulerScheduledTaskServiceServer
	scheduledTaskUsecase *usecase.ScheduledTaskUsecase
}

func NewSchedulerScheduledTaskService(
	scheduledTaskUsecase *usecase.ScheduledTaskUsecase,
) *SchedulerScheduledTaskService {
	return &SchedulerScheduledTaskService{
		scheduledTaskUsecase: scheduledTaskUsecase,
	}
}

func (s *SchedulerScheduledTaskService) RegisterGrpc(gs *grpc.Server) {
	schedulerv1.RegisterSchedulerScheduledTaskServiceServer(gs, s)
}

func (s *SchedulerScheduledTaskService) RegisterHTTP(hs *http.Server) {
}

func (s *SchedulerScheduledTaskService) UpsertSchedulerScheduledTask(ctx context.Context, req *schedulerv1.UpsertSchedulerScheduledTask_Req) (*schedulerv1.UpsertSchedulerScheduledTask_Resp, error) {
	if req == nil || req.GetTitle() == "" || req.GetCronSpec() == "" {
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
	row, err := s.scheduledTaskUsecase.Upsert(ctx, &model.ScheduledTask{
		ID:            req.GetId(),
		HandlerName:   handlerName,
		Title:         req.GetTitle(),
		Description:   req.GetDescription(),
		Enabled:       req.GetEnabled(),
		CronSpec:      req.GetCronSpec(),
		Payload:       req.GetPayload(),
		Timeout:       time.Duration(req.GetTimeoutSeconds()) * time.Second,
		StaleAfter:    staleAfter,
		MaxAttempts:   req.GetMaxAttempts(),
		MisfirePolicy: misfirePolicy,
		AllowOverlap:  req.GetAllowOverlap(),
		UpdatedByID:   req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	resp := &schedulerv1.UpsertSchedulerScheduledTask_Resp{
		Row: &schedulerv1.ScheduledTask{
			Id:             row.ID,
			HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:          row.Title,
			Description:    row.Description,
			Enabled:        row.Enabled,
			CronSpec:       row.CronSpec,
			Payload:        row.Payload,
			TimeoutSeconds: row.TimeoutSeconds(),
			MaxAttempts:    row.MaxAttempts,
			AllowOverlap:   row.AllowOverlap,
			MisfirePolicy:  schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy),
			UpdatedById:    row.UpdatedByID,
		},
	}
	if row.CreatedAt != nil {
		resp.Row.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.Row.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp, nil
}

func (s *SchedulerScheduledTaskService) GetSchedulerScheduledTask(ctx context.Context, req *schedulerv1.GetSchedulerScheduledTask_Req) (*schedulerv1.GetSchedulerScheduledTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	getReq := &usecase.ScheduledTaskGetReq{ID: req.GetId()}
	if req.GetId() == 0 {
		handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
		if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		getReq.HandlerName = handlerName
	}
	row, err := s.scheduledTaskUsecase.Get(ctx, getReq)
	if err != nil {
		return nil, err
	}
	resp := &schedulerv1.GetSchedulerScheduledTask_Resp{
		Row: &schedulerv1.ScheduledTask{
			Id:             row.ID,
			HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:          row.Title,
			Description:    row.Description,
			Enabled:        row.Enabled,
			CronSpec:       row.CronSpec,
			Payload:        row.Payload,
			TimeoutSeconds: row.TimeoutSeconds(),
			MaxAttempts:    row.MaxAttempts,
			AllowOverlap:   row.AllowOverlap,
			MisfirePolicy:  schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy),
			UpdatedById:    row.UpdatedByID,
		},
	}
	if row.CreatedAt != nil {
		resp.Row.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.Row.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp, nil
}

func (s *SchedulerScheduledTaskService) PageSchedulerScheduledTasks(ctx context.Context, req *schedulerv1.PageSchedulerScheduledTasks_Req) (*schedulerv1.PageSchedulerScheduledTasks_Resp, error) {
	query := &usecase.ScheduledTaskPageReq{}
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
	query.Page = commonmodel.PageReqFromProto(req.GetPage())
	pageResp, err := s.scheduledTaskUsecase.Page(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([]*schedulerv1.ScheduledTask, 0, len(pageResp.Rows))
	for _, row := range pageResp.Rows {
		item := &schedulerv1.ScheduledTask{
			Id:             row.ID,
			HandlerName:    schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:          row.Title,
			Description:    row.Description,
			Enabled:        row.Enabled,
			CronSpec:       row.CronSpec,
			Payload:        row.Payload,
			TimeoutSeconds: row.TimeoutSeconds(),
			MaxAttempts:    row.MaxAttempts,
			AllowOverlap:   row.AllowOverlap,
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
	return &schedulerv1.PageSchedulerScheduledTasks_Resp{
		Page: pageResp.Page.ToProto(),
		Rows: rows,
	}, nil
}

func (s *SchedulerScheduledTaskService) ListSchedulerScheduledTaskVersions(ctx context.Context, req *schedulerv1.ListSchedulerScheduledTaskVersions_Req) (*schedulerv1.ListSchedulerScheduledTaskVersions_Resp, error) {
	if req == nil || req.GetScheduledTaskId() <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	page, err := s.scheduledTaskUsecase.PageVersions(ctx, req.GetScheduledTaskId(), commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	resp := &schedulerv1.ListSchedulerScheduledTaskVersions_Resp{Page: page.Page.ToProto(), Rows: make([]*schedulerv1.ScheduledTaskVersion, 0, len(page.Rows))}
	for _, row := range page.Rows {
		item := &schedulerv1.ScheduledTaskVersion{Id: row.ID, ScheduledTaskId: row.ScheduledTaskID, Version: row.Version, HandlerName: schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName), Title: row.Title, Description: row.Description, Enabled: row.Enabled, CronSpec: row.CronSpec, Payload: row.Payload, TimeoutSeconds: row.TimeoutSeconds(), MaxAttempts: row.MaxAttempts, MisfirePolicy: schedulerenum.TaskMisfirePolicyMap.MustToProto(row.MisfirePolicy), AllowOverlap: row.AllowOverlap}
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

func (s *SchedulerScheduledTaskService) ListSchedulerAvailableScheduledTasks(
	ctx context.Context,
	req *schedulerv1.ListSchedulerAvailableScheduledTasks_Req,
) (*schedulerv1.ListSchedulerAvailableScheduledTasks_Resp, error) {
	keyword := ""
	if req.GetQuery() != nil {
		keyword = req.GetQuery().GetKeyword()
	}
	rows, err := s.scheduledTaskUsecase.ListAvailableTasks(ctx, keyword)
	if err != nil {
		return nil, err
	}
	replyRows := make([]*schedulerv1.ListSchedulerAvailableScheduledTasks_Resp_AvailableTask, 0, len(rows))
	for _, row := range rows {
		replyRows = append(replyRows, &schedulerv1.ListSchedulerAvailableScheduledTasks_Resp_AvailableTask{
			HandlerName: schedulerenum.TaskHandlerNameMap.MustToProto(row.HandlerName),
			Title:       row.Title,
			Description: row.Description,
		})
	}
	return &schedulerv1.ListSchedulerAvailableScheduledTasks_Resp{
		Rows: replyRows,
	}, nil
}

func (s *SchedulerScheduledTaskService) PageSchedulerScheduledTaskExecutionRecords(
	ctx context.Context,
	req *schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Req,
) (*schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Resp, error) {
	query, err := s.scheduledExecutionRecordPageRequest(req)
	if err != nil {
		return nil, err
	}
	pageResp, err := s.scheduledTaskUsecase.PageExecutionRecords(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([]*schedulerv1.ScheduledTaskExecutionRecord, 0, len(pageResp.Rows))
	for _, row := range pageResp.Rows {
		item := &schedulerv1.ScheduledTaskExecutionRecord{
			Id:                   row.ID,
			ScheduledTaskId:      row.ScheduledTaskID,
			ScheduledTaskVersion: row.ScheduledTaskVersion,
			TriggerType:          schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
			ScheduleKey:          row.ScheduleKey,
			ScheduledAt:          timestamppb.New(row.ScheduledAt),
			Status:               schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
			Attempt:              row.Attempt,
			MaxAttempts:          row.MaxAttempts,
			TimeoutSeconds:       row.TimeoutSeconds(),
			WorkerId:             row.WorkerID,
			Payload:              row.Payload,
			LastError:            row.LastError,
			TraceId:              row.TraceID,
			OperatorId:           row.OperatorID,
			CanceledById:         row.CanceledByID,
		}
		if row.StartedAt != nil {
			item.StartedAt = timestamppb.New(*row.StartedAt)
		}
		if row.FinishedAt != nil {
			item.FinishedAt = timestamppb.New(*row.FinishedAt)
		}
		if row.Duration != nil {
			item.DurationMs = new(row.Duration.Milliseconds())
		}
		if row.CreatedAt != nil {
			item.CreatedAt = timestamppb.New(*row.CreatedAt)
		}
		if row.UpdatedAt != nil {
			item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
		}
		rows = append(rows, item)
	}
	return &schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Resp{
		Page: pageResp.Page.ToProto(),
		Rows: rows,
	}, nil
}

// scheduledExecutionRecordPageRequest maps this RPC's optional filters directly to the usecase query.
func (s *SchedulerScheduledTaskService) scheduledExecutionRecordPageRequest(req *schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Req) (*usecase.ScheduledTaskExecutionRecordPageReq, error) {
	query := &usecase.ScheduledTaskExecutionRecordPageReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
	filter := req.GetQuery()
	if filter == nil {
		return query, nil
	}
	query.IDs = filter.GetIds()
	query.ScheduledTaskID = filter.ScheduledTaskId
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

func (s *SchedulerScheduledTaskService) TriggerSchedulerScheduledTask(ctx context.Context, req *schedulerv1.TriggerSchedulerScheduledTask_Req) (*schedulerv1.TriggerSchedulerScheduledTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	handlerName, ok := schedulerenum.TaskHandlerNameMap.ToEnum(req.GetHandlerName())
	if req.GetHandlerName() == schedulerv1enum.SchedulerTaskHandlerName_SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED || !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := s.scheduledTaskUsecase.Trigger(ctx, &usecase.TaskTriggerReq{
		HandlerName: handlerName,
		Payload:     req.GetPayload(),
		OperatorID:  req.GetOperatorId(),
	})
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.ScheduledTaskExecutionRecord{
		Id:                   row.ID,
		ScheduledTaskId:      row.ScheduledTaskID,
		ScheduledTaskVersion: row.ScheduledTaskVersion,
		TriggerType:          schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
		ScheduleKey:          row.ScheduleKey,
		ScheduledAt:          timestamppb.New(row.ScheduledAt),
		Status:               schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
		Attempt:              row.Attempt,
		MaxAttempts:          row.MaxAttempts,
		TimeoutSeconds:       row.TimeoutSeconds(),
		WorkerId:             row.WorkerID,
		Payload:              row.Payload,
		LastError:            row.LastError,
		TraceId:              row.TraceID,
		OperatorId:           row.OperatorID,
		CanceledById:         row.CanceledByID,
	}
	if row.StartedAt != nil {
		item.StartedAt = timestamppb.New(*row.StartedAt)
	}
	if row.FinishedAt != nil {
		item.FinishedAt = timestamppb.New(*row.FinishedAt)
	}
	if row.Duration != nil {
		item.DurationMs = new(row.Duration.Milliseconds())
	}
	if row.CreatedAt != nil {
		item.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		item.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return &schedulerv1.TriggerSchedulerScheduledTask_Resp{
		Row: item,
	}, nil
}

func (s *SchedulerScheduledTaskService) CancelSchedulerScheduledTaskExecution(
	ctx context.Context,
	req *schedulerv1.CancelSchedulerScheduledTaskExecution_Req,
) (*schedulerv1.CancelSchedulerScheduledTaskExecution_Resp, error) {
	row, err := s.scheduledTaskUsecase.CancelExecution(ctx, req.GetId(), req.GetOperatorId())
	if err != nil {
		return nil, err
	}
	item := &schedulerv1.ScheduledTaskExecutionRecord{
		Id:                   row.ID,
		ScheduledTaskId:      row.ScheduledTaskID,
		ScheduledTaskVersion: row.ScheduledTaskVersion,
		TriggerType:          schedulerenum.TaskTriggerTypeMap.MustToProto(row.TriggerType),
		ScheduleKey:          row.ScheduleKey,
		ScheduledAt:          timestamppb.New(row.ScheduledAt),
		Status:               schedulerenum.TaskExecutionStatusMap.MustToProto(row.Status),
		Attempt:              row.Attempt,
		MaxAttempts:          row.MaxAttempts,
		TimeoutSeconds:       row.TimeoutSeconds(),
		WorkerId:             row.WorkerID,
		Payload:              row.Payload,
		LastError:            row.LastError,
		TraceId:              row.TraceID,
		OperatorId:           row.OperatorID,
		CanceledById:         row.CanceledByID,
	}
	return &schedulerv1.CancelSchedulerScheduledTaskExecution_Resp{
		Row: item,
	}, nil
}
