package usecase

import (
	"common/pkg/apperror"
	commonclient "common/pkg/client"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	contractcache "scheduler/internal/biz/contract/cache"
	contractevent "scheduler/internal/biz/contract/event"
	contractrepository "scheduler/internal/biz/contract/repository"

	"scheduler/internal/biz/model"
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
	scheduledTaskScheduleRepo        contractevent.ScheduledTaskScheduleRepo
	scheduledTaskVersionRepo         contractrepository.ScheduledTaskVersionRepo
	scheduledTaskExecutionRecordRepo contractrepository.ScheduledTaskExecutionRecordRepo
	tasks                            map[string]Task
	workerPool                       *commonclient.WorkerPool
	workerID                         string
	runningMu                        sync.Mutex
	runningCancel                    map[int64]context.CancelFunc
	activeCount                      int
	activeDone                       chan struct{}
	stopping                         bool
	clockSkewGrace                   time.Duration
	defaultExecutionTimeout          time.Duration
	conf                             *config.Bootstrap
	scheduledTaskVersionCache        contractcache.ScheduledTaskVersionCache
	executionPolicy                  *TaskExecutionPolicy
}

func NewScheduledTaskUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	scheduledTaskRepo contractrepository.ScheduledTaskRepo,
	scheduledTaskScheduleRepo contractevent.ScheduledTaskScheduleRepo,
	scheduledTaskVersionRepo contractrepository.ScheduledTaskVersionRepo,
	executionRepo contractrepository.ScheduledTaskExecutionRecordRepo,
	tasks map[string]Task,
	workerPool *commonclient.WorkerPool,
	conf *config.Bootstrap,
	scheduledTaskVersionCache contractcache.ScheduledTaskVersionCache,
	executionPolicy *TaskExecutionPolicy,
) *ScheduledTaskUsecase {
	activeDone := make(chan struct{})
	close(activeDone)
	defaultExecutionTimeout := 30 * time.Second
	if conf != nil && conf.GetBusiness() != nil && conf.GetBusiness().GetDefaultExecutionTimeout() != nil && conf.GetBusiness().GetDefaultExecutionTimeout().AsDuration() > 0 {
		defaultExecutionTimeout = conf.GetBusiness().GetDefaultExecutionTimeout().AsDuration()
	}
	return &ScheduledTaskUsecase{
		logger:                           logger,
		cronParser:                       cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow),
		tx:                               tx,
		scheduledTaskRepo:                scheduledTaskRepo,
		scheduledTaskScheduleRepo:        scheduledTaskScheduleRepo,
		scheduledTaskVersionRepo:         scheduledTaskVersionRepo,
		scheduledTaskExecutionRecordRepo: executionRepo,
		tasks:                            tasks,
		workerPool:                       workerPool,
		workerID:                         uuid.NewString(),
		runningCancel:                    make(map[int64]context.CancelFunc),
		activeDone:                       activeDone,
		clockSkewGrace:                   10 * time.Second,
		defaultExecutionTimeout:          defaultExecutionTimeout,
		conf:                             conf,
		scheduledTaskVersionCache:        scheduledTaskVersionCache,
		executionPolicy:                  executionPolicy,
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
		maxAttempts, err := u.executionPolicy.ResolveMaxAttempts(row.MaxAttempts)
		if err != nil {
			return nil, err
		}
		row.MaxAttempts = maxAttempts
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
	var version int64
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		saved, err = u.scheduledTaskRepo.Upsert(txCtx, row)
		if err != nil {
			return err
		}
		versionRow, err := u.scheduledTaskVersionRepo.Create(txCtx, saved)
		if err == nil {
			version = versionRow.Version
			err = u.reconcileScheduledTask(txCtx, saved, version)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if err = u.cacheTaskVersion(ctx, saved.ID, version); err != nil && u.logger != nil {
		u.logger.WarnContext(ctx, "scheduled task version cache refresh failed", "task_id", saved.ID, "error", err)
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
		if existing := existingTasks[row.HandlerName]; existing != nil {
			if err = u.tx(ctx, func(txCtx context.Context) error {
				created, err := u.scheduledTaskVersionRepo.EnsureInitial(txCtx, existing)
				if err != nil || !created {
					return err
				}
				return u.scheduledTaskExecutionRecordRepo.BindLegacyVersion(txCtx, existing.ID, 1)
			}); err != nil {
				return err
			}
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
		return u.scheduledTaskRepo.Get(ctx, &contractrepository.ScheduledTaskGetReq{HandlerName: &req.HandlerName})
	}
	if req.ID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := u.scheduledTaskRepo.Get(ctx, &contractrepository.ScheduledTaskGetReq{ID: &req.ID})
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
	if task == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	version, err := u.latestTaskVersion(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	if req.Payload != "" {
		if !json.Valid([]byte(req.Payload)) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		task.Payload = req.Payload
	}
	scheduleKey := uuid.NewString()
	scheduledAt := time.Now().Truncate(time.Second)
	record, err := u.createScheduledExecution(ctx, task, version, scheduledAt, schedulerenum.TaskTriggerTypeManual, scheduleKey, req.OperatorID)
	if err != nil || record == nil {
		return record, err
	}
	if err = u.scheduledTaskScheduleRepo.Publish(ctx, &contractevent.ScheduledTaskScheduleMessage{
		ScheduledTaskID: task.ID, ScheduledTaskVersion: version,
		TriggerType: schedulerenum.TaskTriggerTypeManual, ScheduleKey: scheduleKey,
		ScheduledAt: scheduledAt, Payload: task.Payload, OperatorID: req.OperatorID,
	}); err != nil {
		markErr := u.scheduledTaskExecutionRecordRepo.MarkDispatchFailed(context.WithoutCancel(ctx), record.ID, time.Now(), err.Error())
		if markErr != nil {
			return nil, errors.Join(err, fmt.Errorf("mark scheduled execution dispatch failure: %w", markErr))
		}
		return nil, err
	}
	return record, nil
}

func (u *ScheduledTaskUsecase) CancelExecution(ctx context.Context, id int64, operatorID int64) (*model.ScheduledTaskExecutionRecord, error) {
	record, err := u.scheduledTaskExecutionRecordRepo.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ID: &id})
	if err != nil {
		return nil, err
	}
	if record == nil || record.Status != schedulerenum.TaskExecutionStatusRunning {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	updated, err := u.scheduledTaskExecutionRecordRepo.MarkCanceled(context.WithoutCancel(ctx), id, time.Now(), operatorID)
	if err != nil {
		return nil, err
	}
	if updated != nil {
		u.runningMu.Lock()
		cancel := u.runningCancel[id]
		u.runningMu.Unlock()
		if cancel != nil {
			cancel()
		}
		return updated, nil
	}
	return record, nil
}

// createScheduledExecution 在唯一任务锁下保存执行快照，并处理禁止重叠的跳过记录。
func (u *ScheduledTaskUsecase) createScheduledExecution(
	ctx context.Context,
	task *model.ScheduledTask,
	version int64,
	scheduledAt time.Time,
	triggerType schedulerenum.TaskTriggerType,
	scheduleKey string,
	operatorID int64,
) (*model.ScheduledTaskExecutionRecord, error) {
	scheduledAt = scheduledAt.Truncate(time.Second)
	if task == nil || !task.Enabled && triggerType == schedulerenum.TaskTriggerTypeSchedule {
		return nil, nil
	}
	var resp *contractrepository.ScheduledTaskExecutionRecordCreateResp
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		if !task.AllowOverlap {
			if err := u.scheduledTaskRepo.Lock(txCtx, task.ID); err != nil {
				return err
			}
			running, err := u.scheduledTaskExecutionRecordRepo.HasRunning(txCtx, &contractrepository.ScheduledTaskExecutionRecordHasRunningReq{ScheduledTaskID: task.ID})
			if err != nil {
				return err
			}
			if running {
				finishedAt := time.Now()
				duration := time.Duration(0)
				resp, err = u.scheduledTaskExecutionRecordRepo.Create(txCtx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
					Status: schedulerenum.TaskExecutionStatusSkipped,
					Record: &model.ScheduledTaskExecutionRecord{
						ScheduledTaskID: task.ID, ScheduledTaskVersion: version, TriggerType: triggerType,
						ScheduleKey: scheduleKey, ScheduledAt: scheduledAt, FinishedAt: &finishedAt,
						Duration: &duration, Status: schedulerenum.TaskExecutionStatusSkipped,
						MaxAttempts: task.MaxAttempts, Timeout: task.Timeout, StaleAfter: task.StaleAfter,
						MisfirePolicy: task.MisfirePolicy, Payload: task.Payload,
						LastError: "scheduler task has another running execution", OperatorID: operatorID,
					},
				})
				return err
			}
		}
		resp, err = u.scheduledTaskExecutionRecordRepo.Create(txCtx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
			Status: schedulerenum.TaskExecutionStatusPending,
			Record: &model.ScheduledTaskExecutionRecord{
				ScheduledTaskID: task.ID, ScheduledTaskVersion: version, TriggerType: triggerType,
				ScheduleKey: scheduleKey, ScheduledAt: scheduledAt, Status: schedulerenum.TaskExecutionStatusPending,
				Attempt: 0, MaxAttempts: task.MaxAttempts, Timeout: task.Timeout, StaleAfter: task.StaleAfter,
				MisfirePolicy: task.MisfirePolicy, Payload: task.Payload, OperatorID: operatorID,
			},
		})
		return err
	})
	if err != nil || resp == nil {
		return nil, err
	}
	if resp.Conflict {
		return u.scheduledTaskExecutionRecordRepo.Get(ctx, &contractrepository.ScheduledTaskExecutionRecordGetReq{ScheduledTaskID: &task.ID, ScheduleKey: &scheduleKey})
	}
	return resp.Row, nil
}

// executeScheduledRecord 等待 WorkerPool 完成已 Claim 的记录，并把持久化结果交回消息处理入口。
func (u *ScheduledTaskUsecase) executeScheduledRecord(
	ctx context.Context,
	task *model.ScheduledTask,
	record *model.ScheduledTaskExecutionRecord,
) (*model.ScheduledTaskExecutionRecord, error) {
	result, err := u.submitScheduledExecution(ctx, task, record)
	if err != nil {
		return nil, err
	}
	select {
	case finished := <-result:
		return finished.row, finished.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type scheduledExecutionResult struct {
	row *model.ScheduledTaskExecutionRecord
	err error
}

// submitScheduledExecution 先登记本进程的取消句柄，再把已 Claim 的工作交给公共 WorkerPool。
func (u *ScheduledTaskUsecase) submitScheduledExecution(
	ctx context.Context,
	task *model.ScheduledTask,
	record *model.ScheduledTaskExecutionRecord,
) (chan scheduledExecutionResult, error) {
	executionCtx, finish, err := u.beginExecution(ctx, record.ID)
	if err != nil {
		return nil, err
	}
	resultCh := make(chan scheduledExecutionResult, 1)
	err = u.workerPool.Submit(func() {
		defer finish()
		timeout := record.Timeout
		if timeout <= 0 {
			timeout = u.defaultExecutionTimeout
		}
		runCtx, cancel := context.WithTimeout(executionCtx, timeout)
		defer cancel()
		row, runErr := u.runScheduledRecord(runCtx, task, record)
		resultCh <- scheduledExecutionResult{row: row, err: runErr}
		if runErr != nil && u.logger != nil {
			u.logger.ErrorContext(runCtx, "manually triggered scheduled task failed", "execution_id", record.ID, "error", runErr)
		}
	})
	if err != nil {
		finish()
		return nil, err
	}
	return resultCh, nil
}

// beginExecution 登记本进程的取消句柄；数据库状态仍是跨实例的取消权威。
func (u *ScheduledTaskUsecase) beginExecution(ctx context.Context, id int64) (context.Context, func(), error) {
	executionCtx, cancel := context.WithCancel(ctx)
	u.runningMu.Lock()
	if u.stopping {
		u.runningMu.Unlock()
		cancel()
		return nil, nil, fmt.Errorf("scheduled task executor is stopping")
	}
	if _, exists := u.runningCancel[id]; exists {
		u.runningMu.Unlock()
		cancel()
		return nil, nil, fmt.Errorf("scheduled execution %d is already running", id)
	}
	if u.activeCount == 0 {
		u.activeDone = make(chan struct{})
	}
	u.runningCancel[id] = cancel
	u.activeCount++
	u.runningMu.Unlock()
	var once sync.Once
	finish := func() {
		once.Do(func() {
			cancel()
			u.runningMu.Lock()
			delete(u.runningCancel, id)
			u.activeCount--
			if u.activeCount == 0 {
				close(u.activeDone)
			}
			u.runningMu.Unlock()
		})
	}
	return executionCtx, finish, nil
}

// shutdownExecutions 停止接收新工作、取消运行中 context，并等待 worker 收敛。
func (u *ScheduledTaskUsecase) shutdownExecutions(ctx context.Context) error {
	u.runningMu.Lock()
	u.stopping = true
	done := u.activeDone
	cancels := make([]context.CancelFunc, 0, len(u.runningCancel))
	for _, cancel := range u.runningCancel {
		cancels = append(cancels, cancel)
	}
	u.runningMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runScheduledRecord 执行业务 handler，并以 worker 与 attempt 条件落定本次执行结果。
func (u *ScheduledTaskUsecase) runScheduledRecord(
	ctx context.Context,
	task *model.ScheduledTask,
	record *model.ScheduledTaskExecutionRecord,
) (*model.ScheduledTaskExecutionRecord, error) {
	currentTask := u.tasks[task.HandlerName.String()]
	startedAt := time.Now()
	if record.StartedAt != nil {
		startedAt = *record.StartedAt
	}
	var result *Result
	var taskErr error
	if currentTask == nil {
		taskErr = fmt.Errorf("unknown scheduler task handler: %s", task.HandlerName)
	} else {
		result, taskErr = u.executeScheduledTask(ctx, currentTask, task, record)
	}
	// A process shutdown cancels the handler context. Leave the claimed row recoverable and
	// reject the message so JetStream can redeliver it; administrator cancellation is already
	// persisted by MarkCanceled and wins the conditional MarkFinished update.
	ctxErr := ctx.Err()
	if errors.Is(ctxErr, context.Canceled) && taskErr != nil {
		return nil, ctx.Err()
	}
	if errors.Is(ctxErr, context.Canceled) {
		ctxErr = nil
	}
	finishedAt := time.Now()
	status, lastError := u.executionPolicy.Outcome(ctxErr, taskErr, record.Attempt, record.MaxAttempts)
	if len(lastError) > 2048 {
		lastError = lastError[:2048]
	}
	updated, err := u.scheduledTaskExecutionRecordRepo.MarkFinished(context.WithoutCancel(ctx), &contractrepository.ScheduledTaskExecutionRecordMarkFinishedReq{
		ID: record.ID, WorkerID: record.WorkerID, Attempt: record.Attempt, Status: status,
		FinishedAt: finishedAt, Duration: finishedAt.Sub(startedAt), LastError: lastError,
	})
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, nil
	}
	if status == schedulerenum.TaskExecutionStatusSuccess && result != nil && u.logger != nil {
		u.logger.InfoContext(ctx, "scheduled task completed", "handler_name", task.HandlerName, "execution_id", record.ID, "result", result.Summary)
	}
	return updated.Row, nil
}

// executeScheduledTask 把 handler panic 转为普通失败，使其走统一的 attempts 状态策略。
func (u *ScheduledTaskUsecase) executeScheduledTask(
	ctx context.Context,
	handler Task,
	task *model.ScheduledTask,
	record *model.ScheduledTaskExecutionRecord,
) (result *Result, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("scheduled task handler panicked: %v", recovered)
			if u.logger != nil {
				u.logger.ErrorContext(ctx, "scheduled task handler panicked", "handler_name", task.HandlerName, "execution_id", record.ID, "panic", recovered)
			}
		}
	}()
	return handler.Execute(ctx, Execution{Payload: record.Payload, ScheduledAt: record.ScheduledAt})
}

func (u *ScheduledTaskUsecase) HandleScheduledTaskMessage(ctx context.Context, message *contractevent.ScheduledTaskScheduleMessage) (*contractevent.MessageHandleResult, error) {
	complete := &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}
	if message == nil {
		return complete, nil
	}
	task, err := u.Get(ctx, &ScheduledTaskGetReq{ID: message.ScheduledTaskID})
	if err != nil {
		return nil, err
	}
	var version int64
	if task != nil {
		version, err = u.latestTaskVersion(ctx, task.ID)
		if err != nil {
			return nil, err
		}
	}
	triggerType := message.TriggerType
	if triggerType == "" {
		triggerType = schedulerenum.TaskTriggerTypeSchedule
	}
	if triggerType == schedulerenum.TaskTriggerTypeSchedule && (task == nil || !task.Enabled || version != message.ScheduledTaskVersion) {
		if err := u.scheduledTaskScheduleRepo.DeleteVersion(ctx, message.ScheduledTaskID, message.ScheduledTaskVersion); err != nil {
			return nil, err
		}
		return complete, nil
	}
	if task == nil {
		return complete, nil
	}
	if triggerType == schedulerenum.TaskTriggerTypeSchedule {
		if handled, err := u.handleStaleScheduledMessage(ctx, task, version, message); err != nil || handled {
			return complete, err
		}
	}
	if triggerType == schedulerenum.TaskTriggerTypeManual && message.Payload != "" {
		if !json.Valid([]byte(message.Payload)) {
			return complete, fmt.Errorf("manual scheduled task payload is invalid")
		}
		task.Payload = message.Payload
	}
	record, err := u.createScheduledExecution(ctx, task, version, message.ScheduledAt, triggerType, message.ScheduleKey, message.OperatorID)
	if err != nil {
		return nil, err
	}
	record, result, err := u.claimScheduledRecord(ctx, record)
	if err != nil || result != nil {
		return result, err
	}
	updated, err := u.executeScheduledRecord(ctx, task, record)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return complete, nil
	}
	if updated.Status == schedulerenum.TaskExecutionStatusRetryPending {
		return u.executionPolicy.RetryMessage(), nil
	}
	return complete, nil
}

// handleStaleScheduledMessage 根据错过调度策略决定是否确认当前过期消息。
func (u *ScheduledTaskUsecase) handleStaleScheduledMessage(ctx context.Context, task *model.ScheduledTask, version int64, message *contractevent.ScheduledTaskScheduleMessage) (bool, error) {
	if task.StaleAfter == nil || time.Since(message.ScheduledAt) <= *task.StaleAfter+u.clockSkewGrace {
		return false, nil
	}
	if task.MisfirePolicy == schedulerenum.TaskMisfirePolicySkip {
		return u.recordSkippedExecution(ctx, task, version, message, "scheduler task missed its allowed schedule window")
	}
	if task.MisfirePolicy != schedulerenum.TaskMisfirePolicyExecuteLatest || message.LatestForSubject {
		return false, nil
	}
	return u.recordSkippedExecution(ctx, task, version, message, "scheduler task was superseded by a newer scheduled message")
}

func (u *ScheduledTaskUsecase) recordSkippedExecution(
	ctx context.Context,
	task *model.ScheduledTask,
	version int64,
	message *contractevent.ScheduledTaskScheduleMessage,
	lastError string,
) (bool, error) {
	finishedAt := time.Now()
	duration := time.Duration(0)
	_, err := u.scheduledTaskExecutionRecordRepo.Create(ctx, &contractrepository.ScheduledTaskExecutionRecordCreateReq{
		Status: schedulerenum.TaskExecutionStatusSkipped,
		Record: &model.ScheduledTaskExecutionRecord{
			ScheduledTaskID: task.ID, ScheduledTaskVersion: version,
			TriggerType: schedulerenum.TaskTriggerTypeSchedule, ScheduleKey: message.ScheduleKey,
			ScheduledAt: message.ScheduledAt, FinishedAt: &finishedAt, Duration: &duration,
			Status: schedulerenum.TaskExecutionStatusSkipped, MaxAttempts: task.MaxAttempts,
			Timeout: task.Timeout, StaleAfter: task.StaleAfter, MisfirePolicy: task.MisfirePolicy,
			WorkerID: u.workerID, Payload: task.Payload, LastError: lastError,
		},
	})
	return true, err
}

// claimScheduledRecord 只 Claim 未开始或等待重试的记录；超时中的记录先结束旧 attempt，再由 NATS 决定是否重投。
func (u *ScheduledTaskUsecase) claimScheduledRecord(ctx context.Context, record *model.ScheduledTaskExecutionRecord) (*model.ScheduledTaskExecutionRecord, *contractevent.MessageHandleResult, error) {
	if record == nil {
		return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	if record.Status == schedulerenum.TaskExecutionStatusSuccess || record.Status == schedulerenum.TaskExecutionStatusFailed ||
		record.Status == schedulerenum.TaskExecutionStatusTimeout || record.Status == schedulerenum.TaskExecutionStatusCanceled ||
		record.Status == schedulerenum.TaskExecutionStatusSkipped {
		return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	now := time.Now()
	if record.Status == schedulerenum.TaskExecutionStatusRunning {
		timeout := record.Timeout
		if timeout <= 0 {
			timeout = u.defaultExecutionTimeout
		}
		if record.StartedAt != nil && record.StartedAt.Add(timeout).After(now) {
			return nil, u.executionPolicy.RetryMessage(), nil
		}
		finishedAt := now
		startedAt := finishedAt
		if record.StartedAt != nil {
			startedAt = *record.StartedAt
		}
		status, lastError := u.executionPolicy.Outcome(context.DeadlineExceeded, nil, record.Attempt, record.MaxAttempts)
		finished, err := u.scheduledTaskExecutionRecordRepo.MarkFinished(ctx, &contractrepository.ScheduledTaskExecutionRecordMarkFinishedReq{
			ID: record.ID, WorkerID: record.WorkerID, Attempt: record.Attempt,
			Status: status, FinishedAt: finishedAt, Duration: finishedAt.Sub(startedAt), LastError: lastError,
		})
		if err != nil {
			return nil, nil, err
		}
		if finished == nil || finished.Row == nil ||
			finished.Row.Status == schedulerenum.TaskExecutionStatusRunning ||
			finished.Row.Status == schedulerenum.TaskExecutionStatusRetryPending {
			return nil, u.executionPolicy.RetryMessage(), nil
		}
		return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	claim, err := u.scheduledTaskExecutionRecordRepo.Claim(ctx, &contractrepository.ScheduledTaskExecutionRecordClaimReq{
		ID: record.ID, WorkerID: u.workerID, StartedAt: now,
	})
	if err != nil {
		return nil, nil, err
	}
	if claim == nil || !claim.Claimed || claim.Row == nil {
		return nil, u.executionPolicy.RetryMessage(), nil
	}
	return claim.Row, nil, nil
}

// EnsureSchedule 在任务行锁内逐条对账，避免多实例用旧配置覆盖新 schedule。
func (u *ScheduledTaskUsecase) EnsureSchedule(ctx context.Context) error {
	if err := u.scheduledTaskScheduleRepo.Ensure(ctx); err != nil {
		return err
	}
	rows, err := u.scheduledTaskRepo.List(ctx, nil)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		var current *model.ScheduledTask
		var version int64
		if err = u.tx(ctx, func(txCtx context.Context) error {
			if err := u.scheduledTaskRepo.Lock(txCtx, row.ID); err != nil {
				return err
			}
			current, err = u.scheduledTaskRepo.Get(txCtx, &contractrepository.ScheduledTaskGetReq{ID: &row.ID})
			if err != nil || current == nil {
				return err
			}
			version, err = u.scheduledTaskVersionRepo.LatestVersion(txCtx, row.ID)
			if err != nil {
				return err
			}
			return u.reconcileScheduledTask(txCtx, current, version)
		}); err != nil {
			return err
		}
		if current != nil {
			if err = u.cacheTaskVersion(ctx, row.ID, version); err != nil && u.logger != nil {
				u.logger.WarnContext(ctx, "scheduled task version cache refresh failed", "task_id", row.ID, "error", err)
			}
		}
	}
	return nil
}

// reconcileScheduledTask 在配置事务中只发布启用配置的新版本，不删除任何现有 schedule。
func (u *ScheduledTaskUsecase) reconcileScheduledTask(ctx context.Context, row *model.ScheduledTask, version int64) error {
	if row == nil || !row.Enabled {
		return nil
	}
	subject := fmt.Sprintf("%s.%d", commonenum.SchedulerScheduledTaskScheduleSubjectPrefix, row.ID)
	return u.scheduledTaskScheduleRepo.Schedule(ctx, &contractevent.ScheduledTaskScheduleReq{
		ScheduledTask:        row,
		ScheduledTaskVersion: version,
		Subject:              subject,
		Target:               commonenum.SchedulerScheduledTaskExecuteSubject,
	})
}

// latestTaskVersion 先读缓存，未命中或出错时以版本表为准并回填缓存。
func (u *ScheduledTaskUsecase) latestTaskVersion(ctx context.Context, taskID int64) (int64, error) {
	if u.scheduledTaskVersionCache != nil {
		if value, found, err := u.scheduledTaskVersionCache.Get(ctx, taskID); err == nil && found {
			return value, nil
		}
	}
	version, err := u.scheduledTaskVersionRepo.LatestVersion(ctx, taskID)
	if err != nil {
		return 0, err
	}
	if cacheErr := u.cacheTaskVersion(ctx, taskID, version); cacheErr != nil && u.logger != nil {
		u.logger.WarnContext(ctx, "scheduled task version cache refresh failed", "task_id", taskID, "error", cacheErr)
	}
	return version, nil
}

// cacheTaskVersion 写入失败时清理可能过期的缓存值，后续读取回源数据库。
func (u *ScheduledTaskUsecase) cacheTaskVersion(ctx context.Context, taskID, version int64) error {
	if u.scheduledTaskVersionCache == nil || taskID <= 0 || version <= 0 {
		return nil
	}
	err := u.scheduledTaskVersionCache.Set(ctx, taskID, version)
	if err != nil {
		_ = u.scheduledTaskVersionCache.Delete(ctx, taskID)
	}
	return err
}

func (u *ScheduledTaskUsecase) StartConsuming(ctx context.Context) error {
	return u.scheduledTaskScheduleRepo.Consume(ctx, u.HandleScheduledTaskMessage)
}

func (u *ScheduledTaskUsecase) StopConsuming(ctx context.Context) error {
	if err := u.scheduledTaskScheduleRepo.Stop(ctx); err != nil {
		return err
	}
	return u.shutdownExecutions(ctx)
}
