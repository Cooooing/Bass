package service

import (
	"context"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/util"
	adminschedulerenum "common/proto/gen/bff_bbs_admin/scheduler/enum/v1"
	adminschedulerv1 "common/proto/gen/bff_bbs_admin/scheduler/v1"
	cerrors "common/proto/gen/common/errors/v1"
	schedulerenum "common/proto/gen/scheduler/enum/v1"
	schedulerv1 "common/proto/gen/scheduler/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type SchedulerAdminService struct {
	adminschedulerv1.UnimplementedSchedulerScheduledTaskAdminServiceServer
	adminschedulerv1.UnimplementedSchedulerDelayedTaskAdminServiceServer
	client         *rpc.SchedulerClient
	accountUsecase *usecase.RbacAccountUsecase
}

func NewSchedulerAdminService(client *rpc.SchedulerClient, accountUsecase *usecase.RbacAccountUsecase) *SchedulerAdminService {
	return &SchedulerAdminService{client: client, accountUsecase: accountUsecase}
}

func (s *SchedulerAdminService) accountNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	accounts, err := s.accountUsecase.MapAccounts(ctx, lo.Uniq(lo.Filter(ids, func(id int64, _ int) bool { return id > 0 })))
	if err != nil {
		return nil, err
	}
	return lo.MapValues(accounts, func(account *model.RbacAccount, _ int64) string {
		if account == nil {
			return ""
		}
		return account.Name
	}), nil
}

func (s *SchedulerAdminService) translateSchedulerProto(source proto.Message, target proto.Message) error {
	data, err := protojson.Marshal(source)
	if err != nil {
		return err
	}
	return protojson.Unmarshal(data, target)
}

func (s *SchedulerAdminService) RegisterGrpc(gs *grpc.Server) {
	adminschedulerv1.RegisterSchedulerScheduledTaskAdminServiceServer(gs, s)
	adminschedulerv1.RegisterSchedulerDelayedTaskAdminServiceServer(gs, s)
}

func (s *SchedulerAdminService) RegisterHTTP(hs *http.Server) {
	adminschedulerv1.RegisterSchedulerScheduledTaskAdminServiceHTTPServer(hs, s)
	adminschedulerv1.RegisterSchedulerDelayedTaskAdminServiceHTTPServer(hs, s)
}

func (s *SchedulerAdminService) operatorID(ctx context.Context) (int64, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil || user.ID <= 0 {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	return user.ID, nil
}

func (s *SchedulerAdminService) UpsertScheduledTask(ctx context.Context, req *adminschedulerv1.UpsertScheduledTask_Req) (*adminschedulerv1.UpsertScheduledTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.UpsertSchedulerScheduledTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.ScheduledTask.UpsertSchedulerScheduledTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.UpsertScheduledTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) GetScheduledTask(ctx context.Context, req *adminschedulerv1.GetScheduledTask_Req) (*adminschedulerv1.GetScheduledTask_Resp, error) {
	internalReq := &schedulerv1.GetSchedulerScheduledTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.ScheduledTask.GetSchedulerScheduledTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.GetScheduledTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) PageScheduledTasks(ctx context.Context, req *adminschedulerv1.PageScheduledTasks_Req) (*adminschedulerv1.PageScheduledTasks_Resp, error) {
	internalReq := &schedulerv1.PageSchedulerScheduledTasks_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.ScheduledTask.PageSchedulerScheduledTasks(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.PageScheduledTasks_Resp{}
	if err := s.translateSchedulerProto(internalResp, resp); err != nil {
		return nil, err
	}
	ids := lo.Map(resp.GetRows(), func(row *adminschedulerv1.ScheduledTask, _ int) int64 { return row.GetUpdatedById() })
	names, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *adminschedulerv1.ScheduledTask, _ int) {
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}

func (s *SchedulerAdminService) ListScheduledTaskVersions(ctx context.Context, req *adminschedulerv1.ListScheduledTaskVersions_Req) (*adminschedulerv1.ListScheduledTaskVersions_Resp, error) {
	internalReq := &schedulerv1.ListSchedulerScheduledTaskVersions_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.ScheduledTask.ListSchedulerScheduledTaskVersions(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.ListScheduledTaskVersions_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) ListAvailableScheduledTasks(ctx context.Context, req *adminschedulerv1.ListAvailableScheduledTasks_Req) (*adminschedulerv1.ListAvailableScheduledTasks_Resp, error) {
	internalReq := &schedulerv1.ListSchedulerAvailableScheduledTasks_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.ScheduledTask.ListSchedulerAvailableScheduledTasks(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.ListAvailableScheduledTasks_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) PageScheduledTaskExecutionRecords(ctx context.Context, req *adminschedulerv1.PageScheduledTaskExecutionRecords_Req) (*adminschedulerv1.PageScheduledTaskExecutionRecords_Resp, error) {
	internalReq := &schedulerv1.PageSchedulerScheduledTaskExecutionRecords_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.ScheduledTask.PageSchedulerScheduledTaskExecutionRecords(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.PageScheduledTaskExecutionRecords_Resp{}
	if err := s.translateSchedulerProto(internalResp, resp); err != nil {
		return nil, err
	}
	taskIDs := lo.Uniq(lo.Filter(lo.Map(resp.GetRows(), func(row *adminschedulerv1.ScheduledTaskExecutionRecord, _ int) int64 { return row.GetScheduledTaskId() }), func(id int64, _ int) bool { return id > 0 }))
	userIDs := lo.FlatMap(resp.GetRows(), func(row *adminschedulerv1.ScheduledTaskExecutionRecord, _ int) []int64 {
		return []int64{row.GetOperatorId(), row.GetCanceledById()}
	})
	titles := map[int64]string{}
	handlers := map[int64]schedulerenum.SchedulerTaskHandlerName{}
	if len(taskIDs) > 0 {
		tasks, err := s.client.ScheduledTask.PageSchedulerScheduledTasks(ctx, &schedulerv1.PageSchedulerScheduledTasks_Req{Page: (&commonmodel.PageReq{Page: 1, Size: int64(len(taskIDs))}).ToProto(), Query: &schedulerv1.PageSchedulerScheduledTasks_Req_Query{Ids: taskIDs}})
		if err != nil {
			return nil, err
		}
		titles = lo.Associate(tasks.GetRows(), func(row *schedulerv1.ScheduledTask) (int64, string) { return row.GetId(), row.GetTitle() })
		handlers = lo.Associate(tasks.GetRows(), func(row *schedulerv1.ScheduledTask) (int64, schedulerenum.SchedulerTaskHandlerName) {
			return row.GetId(), row.GetHandlerName()
		})
	}
	names, err := s.accountNames(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *adminschedulerv1.ScheduledTaskExecutionRecord, _ int) {
		row.TaskTitle = titles[row.GetScheduledTaskId()]
		row.TaskHandlerName = adminschedulerenum.SchedulerTaskHandlerName(handlers[row.GetScheduledTaskId()])
		row.OperatorName = names[row.GetOperatorId()]
		row.CanceledByName = names[row.GetCanceledById()]
	})
	return resp, nil
}

func (s *SchedulerAdminService) TriggerScheduledTask(ctx context.Context, req *adminschedulerv1.TriggerScheduledTask_Req) (*adminschedulerv1.TriggerScheduledTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.TriggerSchedulerScheduledTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.ScheduledTask.TriggerSchedulerScheduledTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.TriggerScheduledTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) CancelScheduledTaskExecution(ctx context.Context, req *adminschedulerv1.CancelScheduledTaskExecution_Req) (*adminschedulerv1.CancelScheduledTaskExecution_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.CancelSchedulerScheduledTaskExecution_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.ScheduledTask.CancelSchedulerScheduledTaskExecution(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.CancelScheduledTaskExecution_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) UpsertDelayedTask(ctx context.Context, req *adminschedulerv1.UpsertDelayedTask_Req) (*adminschedulerv1.UpsertDelayedTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.UpsertSchedulerDelayedTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.DelayedTask.UpsertSchedulerDelayedTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.UpsertDelayedTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) GetDelayedTask(ctx context.Context, req *adminschedulerv1.GetDelayedTask_Req) (*adminschedulerv1.GetDelayedTask_Resp, error) {
	internalReq := &schedulerv1.GetSchedulerDelayedTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.DelayedTask.GetSchedulerDelayedTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.GetDelayedTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) PageDelayedTasks(ctx context.Context, req *adminschedulerv1.PageDelayedTasks_Req) (*adminschedulerv1.PageDelayedTasks_Resp, error) {
	internalReq := &schedulerv1.PageSchedulerDelayedTasks_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.DelayedTask.PageSchedulerDelayedTasks(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.PageDelayedTasks_Resp{}
	if err := s.translateSchedulerProto(internalResp, resp); err != nil {
		return nil, err
	}
	ids := lo.Map(resp.GetRows(), func(row *adminschedulerv1.DelayedTask, _ int) int64 { return row.GetUpdatedById() })
	names, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *adminschedulerv1.DelayedTask, _ int) {
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}

func (s *SchedulerAdminService) ListDelayedTaskVersions(ctx context.Context, req *adminschedulerv1.ListDelayedTaskVersions_Req) (*adminschedulerv1.ListDelayedTaskVersions_Resp, error) {
	internalReq := &schedulerv1.ListSchedulerDelayedTaskVersions_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.DelayedTask.ListSchedulerDelayedTaskVersions(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.ListDelayedTaskVersions_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) ListAvailableDelayedTasks(ctx context.Context, req *adminschedulerv1.ListAvailableDelayedTasks_Req) (*adminschedulerv1.ListAvailableDelayedTasks_Resp, error) {
	internalReq := &schedulerv1.ListSchedulerAvailableDelayedTasks_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.DelayedTask.ListSchedulerAvailableDelayedTasks(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.ListAvailableDelayedTasks_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) ScheduleDelayedTask(ctx context.Context, req *adminschedulerv1.ScheduleDelayedTask_Req) (*adminschedulerv1.ScheduleDelayedTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.ScheduleSchedulerDelayedTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.DelayedTask.ScheduleSchedulerDelayedTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.ScheduleDelayedTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) TriggerDelayedTask(ctx context.Context, req *adminschedulerv1.TriggerDelayedTask_Req) (*adminschedulerv1.TriggerDelayedTask_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.TriggerSchedulerDelayedTask_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.DelayedTask.TriggerSchedulerDelayedTask(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.TriggerDelayedTask_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) CancelDelayedTaskExecution(ctx context.Context, req *adminschedulerv1.CancelDelayedTaskExecution_Req) (*adminschedulerv1.CancelDelayedTaskExecution_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	internalReq := &schedulerv1.CancelSchedulerDelayedTaskExecution_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq.OperatorId = id
	internalResp, err := s.client.DelayedTask.CancelSchedulerDelayedTaskExecution(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.CancelDelayedTaskExecution_Resp{}
	return resp, s.translateSchedulerProto(internalResp, resp)
}

func (s *SchedulerAdminService) PageDelayedTaskExecutionRecords(ctx context.Context, req *adminschedulerv1.PageDelayedTaskExecutionRecords_Req) (*adminschedulerv1.PageDelayedTaskExecutionRecords_Resp, error) {
	internalReq := &schedulerv1.PageSchedulerDelayedTaskExecutionRecords_Req{}
	if err := s.translateSchedulerProto(req, internalReq); err != nil {
		return nil, err
	}
	internalResp, err := s.client.DelayedTask.PageSchedulerDelayedTaskExecutionRecords(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &adminschedulerv1.PageDelayedTaskExecutionRecords_Resp{}
	if err := s.translateSchedulerProto(internalResp, resp); err != nil {
		return nil, err
	}
	taskIDs := lo.Uniq(lo.Filter(lo.Map(resp.GetRows(), func(row *adminschedulerv1.DelayedTaskExecutionRecord, _ int) int64 { return row.GetDelayedTaskId() }), func(id int64, _ int) bool { return id > 0 }))
	userIDs := lo.FlatMap(resp.GetRows(), func(row *adminschedulerv1.DelayedTaskExecutionRecord, _ int) []int64 {
		return []int64{row.GetOperatorId(), row.GetCanceledById()}
	})
	titles := map[int64]string{}
	handlers := map[int64]schedulerenum.SchedulerTaskHandlerName{}
	if len(taskIDs) > 0 {
		tasks, err := s.client.DelayedTask.PageSchedulerDelayedTasks(ctx, &schedulerv1.PageSchedulerDelayedTasks_Req{Page: (&commonmodel.PageReq{Page: 1, Size: int64(len(taskIDs))}).ToProto(), Query: &schedulerv1.PageSchedulerDelayedTasks_Req_Query{Ids: taskIDs}})
		if err != nil {
			return nil, err
		}
		titles = lo.Associate(tasks.GetRows(), func(row *schedulerv1.DelayedTask) (int64, string) { return row.GetId(), row.GetTitle() })
		handlers = lo.Associate(tasks.GetRows(), func(row *schedulerv1.DelayedTask) (int64, schedulerenum.SchedulerTaskHandlerName) {
			return row.GetId(), row.GetHandlerName()
		})
	}
	names, err := s.accountNames(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *adminschedulerv1.DelayedTaskExecutionRecord, _ int) {
		row.TaskTitle = titles[row.GetDelayedTaskId()]
		row.TaskHandlerName = adminschedulerenum.SchedulerTaskHandlerName(handlers[row.GetDelayedTaskId()])
		row.OperatorName = names[row.GetOperatorId()]
		row.CanceledByName = names[row.GetCanceledById()]
	})
	return resp, nil
}
