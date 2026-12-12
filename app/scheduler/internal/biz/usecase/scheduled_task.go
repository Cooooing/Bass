package usecase

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	contractcache "scheduler/internal/biz/contract/cache"
	contractevent "scheduler/internal/biz/contract/event"
	contractrepository "scheduler/internal/biz/contract/repository"

	"scheduler/internal/biz/model"
	taskimpl "scheduler/internal/biz/usecase/task"
	"scheduler/internal/config"
	schedulerenum "scheduler/internal/enum"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

type ScheduledTaskUsecase struct {
	logger                           *slog.Logger
	cronParser                       cron.Parser
	tx                               utilent.TxFunc
	scheduledTaskRepo                contractrepository.ScheduledTaskRepo
	scheduledTaskCacheRepo           contractcache.ScheduledTaskCacheRepo
	scheduledTaskScheduleRepo        contractevent.ScheduledTaskScheduleRepo
	scheduledTaskVersionRepo         contractrepository.ScheduledTaskVersionRepo
	scheduledTaskExecutionRecordRepo contractrepository.ScheduledTaskExecutionRecordRepo
	tasks                            map[string]taskimpl.Task
	runningCancelMu                  sync.Mutex
	runningCancels                   map[int64]context.CancelFunc
	runningWG                        sync.WaitGroup
	workerID                         string
	clockSkewGrace                   time.Duration
	defaultExecutionTimeout          time.Duration
}

func NewScheduledTaskUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	scheduledTaskRepo contractrepository.ScheduledTaskRepo,
	scheduledTaskCacheRepo contractcache.ScheduledTaskCacheRepo,
	scheduledTaskScheduleRepo contractevent.ScheduledTaskScheduleRepo,
	scheduledTaskVersionRepo contractrepository.ScheduledTaskVersionRepo,
	executionRepo contractrepository.ScheduledTaskExecutionRecordRepo,
	tasks map[string]taskimpl.Task,
	conf *config.Bootstrap,
) *ScheduledTaskUsecase {
	defaultExecutionTimeout := 30 * time.Second
	if conf != nil && conf.GetBusiness() != nil && conf.GetBusiness().GetDefaultExecutionTimeout() != nil && conf.GetBusiness().GetDefaultExecutionTimeout().AsDuration() > 0 {
		defaultExecutionTimeout = conf.GetBusiness().GetDefaultExecutionTimeout().AsDuration()
	}
	workerID := "scheduler"
	if host, err := os.Hostname(); err == nil && host != "" {
		workerID = host
	}
	return &ScheduledTaskUsecase{
		logger:                           logger,
		cronParser:                       cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow),
		tx:                               tx,
		scheduledTaskRepo:                scheduledTaskRepo,
		scheduledTaskCacheRepo:           scheduledTaskCacheRepo,
		scheduledTaskScheduleRepo:        scheduledTaskScheduleRepo,
		scheduledTaskVersionRepo:         scheduledTaskVersionRepo,
		scheduledTaskExecutionRecordRepo: executionRepo,
		tasks:                            tasks,
		runningCancels:                   make(map[int64]context.CancelFunc),
		workerID:                         workerID,
		clockSkewGrace:                   10 * time.Second,
		defaultExecutionTimeout:          defaultExecutionTimeout,
	}
}

func (u *ScheduledTaskUsecase) Upsert(ctx context.Context, row *model.ScheduledTask) (*model.ScheduledTask, error) {
	if row == nil ||
		row.HandlerName == "" ||
		strings.TrimSpace(row.Title) == "" ||
		strings.TrimSpace(row.CronSpec) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if _, err := u.cronParser.Parse(row.CronSpec); err != nil {
		return nil, err
	}
	if strings.TrimSpace(row.Payload) == "" {
		row.Payload = "{}"
	}
	if !json.Valid([]byte(row.Payload)) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if row.Timeout <= 0 {
		row.Timeout = u.defaultExecutionTimeout
	}
	if row.MaxAttempts <= 0 {
		row.MaxAttempts = 1
	}
	if row.MisfirePolicy == "" {
		row.MisfirePolicy = schedulerenum.TaskMisfirePolicyExecuteLatest
	}
	// 定时任务默认只补最新一次，过期窗口用于避免服务恢复后回放大量失效消息。
	if row.StaleAfter == nil {
		row.StaleAfter = new(time.Duration)
		*row.StaleAfter = 5 * time.Minute
	}
	var saved *model.ScheduledTask
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		saved, err = u.scheduledTaskRepo.Upsert(txCtx, row)
		if err != nil {
			return err
		}
		_, err = u.scheduledTaskVersionRepo.Create(txCtx, saved)
		return err
	})
	if err != nil {
		return nil, err
	}
	_ = u.scheduledTaskCacheRepo.DeleteScheduledTask(ctx, saved.HandlerName.String())
	schedulePrefix := commonenum.SchedulerScheduledTaskScheduleSubjectPrefix
	executeSubject := commonenum.SchedulerScheduledTaskExecuteSubject
	subject := fmt.Sprintf("%s.%d", schedulePrefix, saved.ID)
	if saved.Enabled {
		err = u.scheduledTaskScheduleRepo.Schedule(
			context.WithoutCancel(ctx),
			&contractevent.ScheduledTaskScheduleReq{
				ScheduledTask: saved,
				Subject:       subject,
				Target:        executeSubject,
			},
		)
	} else {
		err = u.scheduledTaskScheduleRepo.Cancel(context.WithoutCancel(ctx), subject)
	}
	if err != nil {
		u.logger.WarnContext(
			ctx,
			"同步定时任务 NATS 调度失败，后续由启动补偿修复",
			"error",
			err,
			"task_id",
			saved.ID,
		)
	}
	return saved, nil
}
func (u *ScheduledTaskUsecase) SeedDefaultTasks(ctx context.Context) error {
	handlerNameStrings := make([]string, 0, len(u.tasks))
	for handlerName := range u.tasks {
		handlerNameStrings = append(handlerNameStrings, handlerName)
	}
	sort.Strings(handlerNameStrings)
	defaultTasks := make([]*model.ScheduledTask, 0)
	for _, handlerName := range handlerNameStrings {
		item := u.tasks[handlerName]
		for _, schedule := range item.DefaultScheduledTasks() {
			if schedule == nil {
				continue
			}
			title := strings.TrimSpace(schedule.Title)
			if title == "" {
				title = item.Title()
			}
			description := strings.TrimSpace(schedule.Description)
			if description == "" {
				description = item.Description()
			}
			defaultTasks = append(defaultTasks, &model.ScheduledTask{
				HandlerName:   item.HandlerName(),
				Title:         title,
				Description:   description,
				Enabled:       schedule.Enabled,
				CronSpec:      schedule.CronSpec,
				Payload:       schedule.Payload,
				Timeout:       schedule.Timeout,
				StaleAfter:    schedule.StaleAfter,
				MaxAttempts:   schedule.MaxAttempts,
				MisfirePolicy: schedule.MisfirePolicy,
				AllowOverlap:  schedule.AllowOverlap,
			})
		}
	}
	if len(defaultTasks) == 0 {
		return nil
	}
	handlerNames := make([]schedulerenum.TaskHandlerName, 0, len(defaultTasks))
	for _, row := range defaultTasks {
		handlerNames = append(handlerNames, row.HandlerName)
	}
	existingRows, err := u.scheduledTaskRepo.Map(ctx, &contractrepository.ScheduledTaskGetReq{HandlerNames: handlerNames})
	if err != nil {
		return err
	}
	existingTasks := make(map[schedulerenum.TaskHandlerName]*model.ScheduledTask, len(existingRows))
	for _, row := range existingRows {
		existingTasks[row.HandlerName] = row
	}
	for _, row := range defaultTasks {
		if existingTasks[row.HandlerName] != nil {
			continue
		}
		if _, err = u.Upsert(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

type ScheduledTaskGetReq struct {
	ID          int64
	HandlerName schedulerenum.TaskHandlerName
}

func (u *ScheduledTaskUsecase) Get(ctx context.Context, req *ScheduledTaskGetReq) (*model.ScheduledTask, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if req.HandlerName != "" {
		row, err := u.scheduledTaskCacheRepo.GetScheduledTask(ctx, req.HandlerName.String())
		if err != nil || row != nil {
			if row != nil && row.Version < 1 {
				row.Version = 1
				_ = u.scheduledTaskCacheRepo.SetScheduledTask(ctx, row)
			}
			return row, err
		}
		row, err = u.scheduledTaskRepo.Get(ctx, &contractrepository.ScheduledTaskGetReq{HandlerName: &req.HandlerName})
		if err == nil && row != nil {
			_ = u.scheduledTaskCacheRepo.SetScheduledTask(ctx, row)
		}
		return row, err
	}
	if req.ID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := u.scheduledTaskRepo.Get(ctx, &contractrepository.ScheduledTaskGetReq{ID: &req.ID})
	if err == nil && row != nil {
		_ = u.scheduledTaskCacheRepo.SetScheduledTask(ctx, row)
	}
	return row, err
}

type ScheduledTaskPageReq struct {
	Page        *commonmodel.PageReq
	IDs         []int64
	HandlerName *schedulerenum.TaskHandlerName
	Title       *string
	Enabled     *bool
}

type ScheduledTaskPageResp struct {
	Rows []*model.ScheduledTask
	Page *commonmodel.PageResp
}

func (u *ScheduledTaskUsecase) Page(ctx context.Context, req *ScheduledTaskPageReq) (*ScheduledTaskPageResp, error) {
	if req == nil {
		req = &ScheduledTaskPageReq{}
	}
	pageResp, err := u.scheduledTaskRepo.Page(ctx, &contractrepository.ScheduledTaskGetReq{
		IDs:         req.IDs,
		HandlerName: req.HandlerName,
		Title:       req.Title,
		Enabled:     req.Enabled,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &ScheduledTaskPageResp{Rows: pageResp.Rows, Page: pageResp.Page}, nil
}

func (u *ScheduledTaskUsecase) PageVersions(ctx context.Context, taskID int64, page *commonmodel.PageReq) (*contractrepository.ScheduledTaskVersionPageResp, error) {
	return u.scheduledTaskVersionRepo.Page(ctx, &contractrepository.ScheduledTaskVersionGetReq{ScheduledTaskID: &taskID}, page)
}

func (u *ScheduledTaskUsecase) ListAvailableTasks(_ context.Context, keyword string) ([]*model.AvailableTask, error) {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	rows := make([]*model.AvailableTask, 0, len(u.tasks))
	for _, item := range u.tasks {
		row := &model.AvailableTask{
			HandlerName: item.HandlerName(),
			Title:       item.Title(),
			Description: item.Description(),
		}
		if keyword == "" ||
			strings.Contains(strings.ToLower(row.HandlerName.String()), keyword) ||
			strings.Contains(strings.ToLower(row.Title), keyword) ||
			strings.Contains(strings.ToLower(row.Description), keyword) {
			rows = append(rows, row)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].HandlerName < rows[j].HandlerName })
	return rows, nil
}

type ScheduledTaskExecutionRecordPageReq struct {
	Page            *commonmodel.PageReq
	IDs             []int64
	ScheduledTaskID *int64
	Status          *schedulerenum.TaskExecutionStatus
	TriggerType     *schedulerenum.TaskTriggerType
	ScheduledAtFrom *time.Time
	ScheduledAtTo   *time.Time
	StartedAtFrom   *time.Time
	StartedAtTo     *time.Time
	FinishedAtFrom  *time.Time
	FinishedAtTo    *time.Time
	DurationMsFrom  *int64
	DurationMsTo    *int64
}

type ScheduledTaskExecutionRecordPageResp struct {
	Rows []*model.ScheduledTaskExecutionRecord
	Page *commonmodel.PageResp
}

func (u *ScheduledTaskUsecase) PageExecutionRecords(ctx context.Context, req *ScheduledTaskExecutionRecordPageReq) (*ScheduledTaskExecutionRecordPageResp, error) {
	if req == nil {
		req = &ScheduledTaskExecutionRecordPageReq{}
	}
	pageResp, err := u.scheduledTaskExecutionRecordRepo.Page(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{
		IDs:             req.IDs,
		ScheduledTaskID: req.ScheduledTaskID,
		Status:          req.Status,
		TriggerType:     req.TriggerType,
		ScheduledAtFrom: req.ScheduledAtFrom,
		ScheduledAtTo:   req.ScheduledAtTo,
		StartedAtFrom:   req.StartedAtFrom,
		StartedAtTo:     req.StartedAtTo,
		FinishedAtFrom:  req.FinishedAtFrom,
		FinishedAtTo:    req.FinishedAtTo,
		DurationMsFrom:  req.DurationMsFrom,
		DurationMsTo:    req.DurationMsTo,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &ScheduledTaskExecutionRecordPageResp{Rows: pageResp.Rows, Page: pageResp.Page}, nil
}

type TaskTriggerReq struct {
	HandlerName schedulerenum.TaskHandlerName
	Payload     string
	OperatorID  int64
}

func (u *ScheduledTaskUsecase) Trigger(ctx context.Context, req *TaskTriggerReq) (*model.ScheduledTaskExecutionRecord, error) {
	if req == nil || req.HandlerName == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	task, err := u.Get(ctx, &ScheduledTaskGetReq{HandlerName: req.HandlerName})
	if err != nil {
		return nil, err
	}
	if req.Payload != "" {
		if !json.Valid([]byte(req.Payload)) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		task.Payload = req.Payload
	}
	record, err := u.createScheduledExecution(
		ctx,
		task,
		time.Now().Truncate(time.Second),
		schedulerenum.TaskTriggerTypeManual,
		uuid.NewString(),
		req.OperatorID,
	)
	if err != nil || record == nil {
		return record, err
	}
	u.runningWG.Go(func() {
		_, _ = u.executeScheduledRecord(context.WithoutCancel(ctx), task, record)
	})
	return record, nil
}

func (u *ScheduledTaskUsecase) CancelExecution(ctx context.Context, id int64, operatorID int64) (*model.ScheduledTaskExecutionRecord, error) {
	record, err := u.scheduledTaskExecutionRecordRepo.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ID: &id})
	if err != nil {
		return nil, err
	}
	if record.Status != schedulerenum.TaskExecutionStatusRunning {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	u.runningCancelMu.Lock()
	cancel := u.runningCancels[id]
	u.runningCancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
	updated, err := u.scheduledTaskExecutionRecordRepo.MarkCanceled(context.WithoutCancel(ctx), id, time.Now(), operatorID)
	if err != nil {
		return nil, err
	}
	if updated != nil {
		return updated, nil
	}
	return record, nil
}

func (u *ScheduledTaskUsecase) createScheduledExecution(
	ctx context.Context,
	task *model.ScheduledTask,
	scheduledAt time.Time,
	triggerType schedulerenum.TaskTriggerType,
	scheduleKey string,
	operatorID int64,
) (*model.ScheduledTaskExecutionRecord, error) {
	scheduledAt = scheduledAt.Truncate(time.Second)
	if task == nil || !task.Enabled && triggerType == schedulerenum.TaskTriggerTypeSchedule {
		return nil, nil
	}
	if !task.AllowOverlap {
		running, err := u.scheduledTaskExecutionRecordRepo.HasRunning(ctx, &contractrepository.ScheduledTaskExecutionRecordHasRunningReq{ScheduledTaskID: task.ID})
		if err != nil {
			return nil, err
		}
		if running {
			finishedAt := time.Now()
			duration := time.Duration(0)
			resp, err := u.scheduledTaskExecutionRecordRepo.Create(ctx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
				Status: schedulerenum.TaskExecutionStatusSkipped,
				Record: &model.ScheduledTaskExecutionRecord{
					ScheduledTaskID:      task.ID,
					ScheduledTaskVersion: task.Version,
					TriggerType:          triggerType,
					ScheduleKey:          scheduleKey,
					ScheduledAt:          scheduledAt,
					FinishedAt:           &finishedAt,
					Duration:             &duration,
					Status:               schedulerenum.TaskExecutionStatusSkipped,
					Attempt:              0,
					MaxAttempts:          task.MaxAttempts,
					Timeout:              task.Timeout,
					StaleAfter:           task.StaleAfter,
					MisfirePolicy:        task.MisfirePolicy,
					WorkerID:             u.workerID,
					Payload:              task.Payload,
					LastError:            "scheduler task has another running execution",
					OperatorID:           operatorID,
				},
			})
			if err != nil || resp == nil || resp.Conflict {
				return nil, err
			}
			return resp.Row, nil
		}
	}
	startedAt := time.Now()
	resp, err := u.scheduledTaskExecutionRecordRepo.Create(ctx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
		Status: schedulerenum.TaskExecutionStatusRunning,
		Record: &model.ScheduledTaskExecutionRecord{
			ScheduledTaskID:      task.ID,
			ScheduledTaskVersion: task.Version,
			TriggerType:          triggerType,
			ScheduleKey:          scheduleKey,
			ScheduledAt:          scheduledAt,
			StartedAt:            &startedAt,
			Status:               schedulerenum.TaskExecutionStatusRunning,
			Attempt:              1,
			MaxAttempts:          task.MaxAttempts,
			Timeout:              task.Timeout,
			StaleAfter:           task.StaleAfter,
			MisfirePolicy:        task.MisfirePolicy,
			WorkerID:             u.workerID,
			Payload:              task.Payload,
			OperatorID:           operatorID,
		},
	})
	if err != nil || resp == nil {
		return nil, err
	}
	if resp.Conflict {
		return u.scheduledTaskExecutionRecordRepo.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ScheduledTaskID: &task.ID, ScheduleKey: &scheduleKey})
	}
	return resp.Row, nil
}

func (u *ScheduledTaskUsecase) executeScheduledRecord(
	ctx context.Context,
	task *model.ScheduledTask,
	record *model.ScheduledTaskExecutionRecord,
) (*model.ScheduledTaskExecutionRecord, error) {
	timeout := record.Timeout
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	u.runningCancelMu.Lock()
	u.runningCancels[record.ID] = cancel
	u.runningCancelMu.Unlock()
	defer func() {
		u.runningCancelMu.Lock()
		delete(u.runningCancels, record.ID)
		u.runningCancelMu.Unlock()
	}()
	currentTask, ok := u.tasks[task.HandlerName.String()]
	var result *taskimpl.Result
	var err error
	if ok {
		result, err = currentTask.Execute(execCtx, taskimpl.Execution{Payload: record.Payload, ScheduledAt: record.ScheduledAt})
	} else {
		err = fmt.Errorf("unknown scheduler task handler: %s", task.HandlerName)
	}
	finishedAt := time.Now()
	duration := time.Duration(0)
	if record.StartedAt != nil {
		duration = finishedAt.Sub(*record.StartedAt)
	}
	statusValue := schedulerenum.TaskExecutionStatusSuccess
	lastError := ""
	switch {
	case errors.Is(execCtx.Err(), context.Canceled):
		statusValue = schedulerenum.TaskExecutionStatusCanceled
		lastError = execCtx.Err().Error()
	case errors.Is(execCtx.Err(), context.DeadlineExceeded):
		statusValue = schedulerenum.TaskExecutionStatusTimeout
		lastError = execCtx.Err().Error()
		if record.Attempt < record.MaxAttempts {
			statusValue = schedulerenum.TaskExecutionStatusRetryPending
		}
	case err != nil:
		statusValue = schedulerenum.TaskExecutionStatusFailed
		lastError = err.Error()
		if record.Attempt < record.MaxAttempts {
			statusValue = schedulerenum.TaskExecutionStatusRetryPending
		}
	}
	if len(lastError) > 2048 {
		lastError = lastError[:2048]
	}
	resp, markErr := u.scheduledTaskExecutionRecordRepo.MarkFinished(
		context.WithoutCancel(ctx),
		&contractrepository.ScheduledTaskExecutionRecordMarkFinishedReq{
			ID:         record.ID,
			WorkerID:   record.WorkerID,
			Attempt:    record.Attempt,
			Status:     statusValue,
			FinishedAt: finishedAt,
			Duration:   duration,
			LastError:  lastError,
		},
	)
	if markErr != nil {
		u.logger.ErrorContext(context.WithoutCancel(ctx), "mark scheduled task execution finished failed", constant.LogFieldErr, markErr, constant.LogFieldExecutionID, record.ID)
		return nil, markErr
	}
	if resp == nil {
		return nil, nil
	}
	if statusValue == schedulerenum.TaskExecutionStatusSuccess && result != nil {
		u.logger.InfoContext(ctx, "scheduled task completed", "handler_name", task.HandlerName, constant.LogFieldExecutionID, record.ID, "result", result.Summary)
	}
	return resp.Row, nil
}

func (u *ScheduledTaskUsecase) HandleScheduledTaskMessage(ctx context.Context, message *contractevent.ScheduledTaskScheduleMessage) (*contractevent.MessageHandleResult, error) {
	if message == nil {
		return u.completeMessage(), nil
	}
	task, err := u.Get(ctx, &ScheduledTaskGetReq{ID: message.ScheduledTaskID})
	if err != nil {
		return nil, err
	}
	if task == nil || !task.Enabled || task.Version != message.ScheduledTaskVersion {
		return u.completeMessage(), nil
	}
	if handled, err := u.handleStaleScheduledMessage(ctx, task, message); err != nil || handled {
		return u.completeMessage(), err
	}
	record, err := u.createScheduledExecution(ctx, task, message.ScheduledAt, schedulerenum.TaskTriggerTypeSchedule, message.ScheduleKey, 0)
	if err != nil {
		return nil, err
	}
	record, result, err := u.claimScheduledRecord(ctx, record)
	if err != nil || result != nil {
		return result, err
	}
	u.runningWG.Add(1)
	defer u.runningWG.Done()
	updated, err := u.executeScheduledRecord(ctx, task, record)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return u.completeMessage(), nil
	}
	return u.executionMessageResult(updated)
}

func (*ScheduledTaskUsecase) completeMessage() *contractevent.MessageHandleResult {
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}
}

// handleStaleScheduledMessage 根据错过调度策略决定是否确认当前过期消息。
func (u *ScheduledTaskUsecase) handleStaleScheduledMessage(ctx context.Context, task *model.ScheduledTask, message *contractevent.ScheduledTaskScheduleMessage) (bool, error) {
	if task.StaleAfter == nil || time.Since(message.ScheduledAt) <= *task.StaleAfter+u.clockSkewGrace {
		return false, nil
	}
	if task.MisfirePolicy == schedulerenum.TaskMisfirePolicySkip {
		return true, nil
	}
	if task.MisfirePolicy != schedulerenum.TaskMisfirePolicyExecuteLatest || message.LatestForSubject {
		return false, nil
	}
	finishedAt := time.Now()
	duration := time.Duration(0)
	_, _ = u.scheduledTaskExecutionRecordRepo.Create(ctx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
		Status: schedulerenum.TaskExecutionStatusSkipped,
		Record: &model.ScheduledTaskExecutionRecord{ScheduledTaskID: task.ID, ScheduledTaskVersion: task.Version, TriggerType: schedulerenum.TaskTriggerTypeSchedule, ScheduleKey: message.ScheduleKey, ScheduledAt: message.ScheduledAt, FinishedAt: &finishedAt, Duration: &duration, Status: schedulerenum.TaskExecutionStatusSkipped, MaxAttempts: task.MaxAttempts, Timeout: task.Timeout, StaleAfter: task.StaleAfter, MisfirePolicy: task.MisfirePolicy, WorkerID: u.workerID, Payload: task.Payload, LastError: "scheduler task message is stale"},
	})
	return true, nil
}

// claimScheduledRecord 根据执行记录状态确认消息、等待租约或取得本节点执行权。
func (u *ScheduledTaskUsecase) claimScheduledRecord(ctx context.Context, record *model.ScheduledTaskExecutionRecord) (*model.ScheduledTaskExecutionRecord, *contractevent.MessageHandleResult, error) {
	if record == nil || record.Status == schedulerenum.TaskExecutionStatusSkipped || record.Status == schedulerenum.TaskExecutionStatusSuccess || record.Status == schedulerenum.TaskExecutionStatusFailed || record.Status == schedulerenum.TaskExecutionStatusTimeout || record.Status == schedulerenum.TaskExecutionStatusCanceled {
		return nil, u.completeMessage(), nil
	}
	if record.Status == schedulerenum.TaskExecutionStatusRunning {
		if record.WorkerID == u.workerID {
			return record, nil, nil
		}
		if record.StartedAt != nil && record.StartedAt.Add(record.Timeout).After(time.Now()) {
			return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry, RetryAfter: time.Until(record.StartedAt.Add(record.Timeout))}, nil
		}
		if record.Attempt >= record.MaxAttempts {
			if err := u.markExpiredRecord(ctx, record); err != nil {
				return nil, nil, err
			}
			return nil, u.completeMessage(), nil
		}
		claim, err := u.scheduledTaskExecutionRecordRepo.Claim(ctx, &contractrepository.ScheduledTaskExecutionRecordClaimReq{ID: record.ID, WorkerID: u.workerID, StartedAt: time.Now()})
		if err != nil || claim == nil || !claim.Claimed || claim.Row == nil {
			return nil, nil, err
		}
		return claim.Row, nil, nil
	}
	if record.Status == schedulerenum.TaskExecutionStatusRetryPending || record.Status == schedulerenum.TaskExecutionStatusPending {
		claim, err := u.scheduledTaskExecutionRecordRepo.Claim(ctx, &contractrepository.ScheduledTaskExecutionRecordClaimReq{ID: record.ID, WorkerID: u.workerID, StartedAt: time.Now()})
		if err != nil || claim == nil || !claim.Claimed || claim.Row == nil {
			return nil, nil, err
		}
		return claim.Row, nil, nil
	}
	return record, nil, nil
}

func (u *ScheduledTaskUsecase) markExpiredRecord(ctx context.Context, record *model.ScheduledTaskExecutionRecord) error {
	finishedAt := time.Now()
	duration := time.Duration(0)
	if record.StartedAt != nil {
		duration = finishedAt.Sub(*record.StartedAt)
	}
	_, err := u.scheduledTaskExecutionRecordRepo.MarkFinished(ctx, &contractrepository.ScheduledTaskExecutionRecordMarkFinishedReq{ID: record.ID, WorkerID: record.WorkerID, Attempt: record.Attempt, Status: schedulerenum.TaskExecutionStatusTimeout, FinishedAt: finishedAt, Duration: duration, LastError: "scheduler task running lease expired"})
	return err
}

// executionMessageResult 将业务执行结果转换为 NATS 消费确认或重试动作。
func (u *ScheduledTaskUsecase) executionMessageResult(record *model.ScheduledTaskExecutionRecord) (*contractevent.MessageHandleResult, error) {
	if record.Status != schedulerenum.TaskExecutionStatusRetryPending {
		return u.completeMessage(), nil
	}
	base, capValue := 5*time.Second, 5*time.Minute
	factor := 1 << max(0, int(record.Attempt)-1)
	delay := min(time.Duration(factor)*base, capValue)
	jitter, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(delay/2)+1))
	if err != nil {
		return nil, err
	}
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry, RetryAfter: delay + time.Duration(jitter.Int64())}, nil
}

func (u *ScheduledTaskUsecase) EnsureSchedule(ctx context.Context) error {
	// 启动时只重建调度源，不清理已投递的 target 消息和 durable cursor。
	if err := u.scheduledTaskScheduleRepo.Ensure(ctx); err != nil {
		return err
	}
	schedulePrefix := commonenum.SchedulerScheduledTaskScheduleSubjectPrefix
	if err := u.scheduledTaskScheduleRepo.Cancel(ctx, schedulePrefix+".>"); err != nil {
		return err
	}
	executeSubject := commonenum.SchedulerScheduledTaskExecuteSubject
	enabled := true
	rows, err := u.scheduledTaskRepo.List(ctx, &contractrepository.ScheduledTaskGetReq{Enabled: &enabled})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row == nil || !row.Enabled {
			continue
		}
		if err = u.scheduledTaskScheduleRepo.Schedule(ctx, &contractevent.ScheduledTaskScheduleReq{
			ScheduledTask: row,
			Subject:       fmt.Sprintf("%s.%d", schedulePrefix, row.ID),
			Target:        executeSubject,
		}); err != nil {
			return err
		}
	}
	return nil
}
func (u *ScheduledTaskUsecase) StartConsuming(ctx context.Context) error {
	return u.scheduledTaskScheduleRepo.Consume(ctx, u.HandleScheduledTaskMessage)
}

func (u *ScheduledTaskUsecase) StopConsuming(ctx context.Context) error {
	if err := u.scheduledTaskScheduleRepo.Stop(ctx); err != nil {
		return err
	}
	u.runningCancelMu.Lock()
	cancels := make([]context.CancelFunc, 0, len(u.runningCancels))
	for _, cancel := range u.runningCancels {
		cancels = append(cancels, cancel)
	}
	u.runningCancelMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	done := make(chan struct{})
	var waitWG sync.WaitGroup
	waitWG.Go(func() {
		u.runningWG.Wait()
		close(done)
	})
	stopRunningCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	select {
	case <-done:
		return nil
	case <-stopRunningCtx.Done():
		return stopRunningCtx.Err()
	}
}
