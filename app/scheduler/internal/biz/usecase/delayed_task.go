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
	schedulerenum "scheduler/internal/enum"

	"github.com/google/uuid"
)

type DelayedTaskUsecase struct {
	logger               *slog.Logger
	tx                   utilent.TxFunc
	repo                 contractrepository.DelayedTaskRepo
	delayedTaskCacheRepo contractcache.DelayedTaskCacheRepo
	versionRepo          contractrepository.DelayedTaskVersionRepo
	executionRepo        contractrepository.DelayedTaskExecutionRecordRepo
	scheduleRepo         contractevent.DelayedTaskScheduleRepo
	tasks                map[string]taskimpl.Task
	workerID             string
	runningMu            sync.Mutex
	runningCancel        map[int64]context.CancelFunc
	clockSkewGrace       time.Duration
}

func NewDelayedTaskUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	delayedTaskRepo contractrepository.DelayedTaskRepo,
	delayedTaskCacheRepo contractcache.DelayedTaskCacheRepo,
	versionRepo contractrepository.DelayedTaskVersionRepo,
	executionRepo contractrepository.DelayedTaskExecutionRecordRepo,
	scheduleRepo contractevent.DelayedTaskScheduleRepo,
	tasks map[string]taskimpl.Task,
) *DelayedTaskUsecase {
	workerID := "scheduler"
	if host, err := os.Hostname(); err == nil && host != "" {
		workerID = host
	}
	return &DelayedTaskUsecase{
		logger:               logger,
		tx:                   tx,
		repo:                 delayedTaskRepo,
		delayedTaskCacheRepo: delayedTaskCacheRepo,
		versionRepo:          versionRepo,
		executionRepo:        executionRepo,
		scheduleRepo:         scheduleRepo,
		tasks:                tasks,
		workerID:             workerID,
		runningCancel:        make(map[int64]context.CancelFunc),
		clockSkewGrace:       10 * time.Second,
	}
}

func (u *DelayedTaskUsecase) Upsert(ctx context.Context, row *model.DelayedTask) (*model.DelayedTask, error) {
	if row == nil ||
		row.HandlerName == "" ||
		strings.TrimSpace(row.Title) == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if row.Timeout <= 0 {
		row.Timeout = 30 * time.Second
	}
	if row.MaxAttempts <= 0 {
		row.MaxAttempts = 3
	}
	if row.MisfirePolicy == "" {
		row.MisfirePolicy = schedulerenum.TaskMisfirePolicyExecuteAll
	}
	var saved *model.DelayedTask
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		saved, err = u.repo.Upsert(txCtx, row)
		if err != nil {
			return err
		}
		_, err = u.versionRepo.Create(txCtx, saved)
		return err
	})
	if err != nil {
		return nil, err
	}
	_ = u.delayedTaskCacheRepo.DeleteDelayedTask(ctx, saved.HandlerName.String())
	return saved, nil
}

func (u *DelayedTaskUsecase) SeedDefaultTasks(ctx context.Context) error {
	handlerNameStrings := make([]string, 0, len(u.tasks))
	for handlerName := range u.tasks {
		handlerNameStrings = append(handlerNameStrings, handlerName)
	}
	sort.Strings(handlerNameStrings)
	defaultTasks := make([]*model.DelayedTask, 0)
	for _, handlerName := range handlerNameStrings {
		item := u.tasks[handlerName]
		for _, task := range item.DefaultDelayedTasks() {
			if task == nil {
				continue
			}
			title := strings.TrimSpace(task.Title)
			if title == "" {
				title = item.Title()
			}
			description := strings.TrimSpace(task.Description)
			if description == "" {
				description = item.Description()
			}
			defaultTasks = append(defaultTasks, &model.DelayedTask{
				HandlerName:   item.HandlerName(),
				Title:         title,
				Description:   description,
				Enabled:       task.Enabled,
				Timeout:       task.Timeout,
				StaleAfter:    task.StaleAfter,
				MaxAttempts:   task.MaxAttempts,
				MisfirePolicy: task.MisfirePolicy,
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
	existingRows, err := u.repo.Map(ctx, &contractrepository.DelayedTaskGetReq{HandlerNames: handlerNames})
	if err != nil {
		return err
	}
	existingTasks := make(map[schedulerenum.TaskHandlerName]*model.DelayedTask, len(existingRows))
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

type DelayedTaskGetReq struct {
	ID          int64
	HandlerName schedulerenum.TaskHandlerName
}

func (u *DelayedTaskUsecase) Get(ctx context.Context, req *DelayedTaskGetReq) (*model.DelayedTask, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if req.HandlerName != "" {
		row, err := u.delayedTaskCacheRepo.GetDelayedTask(ctx, req.HandlerName.String())
		if err != nil || row != nil {
			if row != nil && row.Version < 1 {
				row.Version = 1
				_ = u.delayedTaskCacheRepo.SetDelayedTask(ctx, row)
			}
			return row, err
		}
		row, err = u.repo.Get(ctx, &contractrepository.DelayedTaskGetReq{HandlerName: &req.HandlerName})
		if err == nil && row != nil {
			_ = u.delayedTaskCacheRepo.SetDelayedTask(ctx, row)
		}
		return row, err
	}
	if req.ID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := u.repo.Get(ctx, &contractrepository.DelayedTaskGetReq{ID: &req.ID})
	if err == nil && row != nil {
		_ = u.delayedTaskCacheRepo.SetDelayedTask(ctx, row)
	}
	return row, err
}

type DelayedTaskPageReq struct {
	Page        *commonmodel.PageReq
	IDs         []int64
	HandlerName *schedulerenum.TaskHandlerName
	Title       *string
	Enabled     *bool
}

type DelayedTaskPageResp struct {
	Rows []*model.DelayedTask
	Page *commonmodel.PageResp
}

func (u *DelayedTaskUsecase) Page(ctx context.Context, req *DelayedTaskPageReq) (*DelayedTaskPageResp, error) {
	if req == nil {
		req = &DelayedTaskPageReq{}
	}
	resp, err := u.repo.Page(ctx, &contractrepository.DelayedTaskGetReq{
		IDs:         req.IDs,
		HandlerName: req.HandlerName,
		Title:       req.Title,
		Enabled:     req.Enabled,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &DelayedTaskPageResp{Rows: resp.Rows, Page: resp.Page}, nil
}

func (u *DelayedTaskUsecase) PageVersions(ctx context.Context, taskID int64, page *commonmodel.PageReq) (*contractrepository.DelayedTaskVersionPageResp, error) {
	return u.versionRepo.Page(ctx, &contractrepository.DelayedTaskVersionGetReq{DelayedTaskID: &taskID}, page)
}

func (u *DelayedTaskUsecase) ListAvailableTasks(_ context.Context, keyword string) ([]*model.AvailableTask, error) {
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

type DelayedTaskScheduleReq struct {
	HandlerName    schedulerenum.TaskHandlerName
	Payload        string
	ScheduledAt    time.Time
	IdempotencyKey string
	BusinessKey    string
	TriggerType    schedulerenum.TaskTriggerType
	OperatorID     int64
}

func (u *DelayedTaskUsecase) Schedule(ctx context.Context, req *DelayedTaskScheduleReq) (*model.DelayedTaskExecutionRecord, error) {
	if req == nil || req.ScheduledAt.IsZero() {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if req.HandlerName == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	payload := strings.TrimSpace(req.Payload)
	if payload == "" {
		payload = "{}"
	}
	if !json.Valid([]byte(payload)) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	task, err := u.Get(ctx, &DelayedTaskGetReq{HandlerName: req.HandlerName})
	if err != nil {
		return nil, err
	}
	if task == nil || !task.Enabled {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	triggerType := req.TriggerType
	if triggerType == "" {
		triggerType = schedulerenum.TaskTriggerTypeSchedule
	}
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = uuid.NewString()
	}
	// 延迟任务配置不保存单次执行参数，执行实例在记录表中保存完整快照。
	record := &model.DelayedTaskExecutionRecord{
		DelayedTaskID:      task.ID,
		DelayedTaskVersion: task.Version,
		IdempotencyKey:     idempotencyKey,
		BusinessKey:        strings.TrimSpace(req.BusinessKey),
		TriggerType:        triggerType,
		ScheduleKey:        uuid.NewString(),
		ScheduledAt:        req.ScheduledAt.Truncate(time.Second),
		Status:             schedulerenum.TaskExecutionStatusPending,
		Attempt:            0,
		MaxAttempts:        task.MaxAttempts,
		Timeout:            task.Timeout,
		StaleAfter:         task.StaleAfter,
		MisfirePolicy:      task.MisfirePolicy,
		Payload:            payload,
		OperatorID:         req.OperatorID,
	}
	var created *contractrepository.DelayedTaskExecutionRecordCreateResp
	var canceled []*model.DelayedTaskExecutionRecord
	err = u.tx(ctx, func(txCtx context.Context) error {
		var err error
		if record.BusinessKey != "" {
			canceled, err = u.executionRepo.CancelByBusinessKey(txCtx, record.BusinessKey, time.Now(), req.OperatorID)
			if err != nil {
				return err
			}
		}
		created, err = u.executionRepo.CreatePending(txCtx, record)
		return err
	})
	if err != nil {
		return nil, err
	}
	if created == nil || created.Row == nil {
		return nil, nil
	}
	if created.Conflict {
		return created.Row, nil
	}
	schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
	for _, row := range canceled {
		_ = u.scheduleRepo.Cancel(context.WithoutCancel(ctx), fmt.Sprintf("%s.%d", schedulePrefix, row.ID))
	}
	executeSubject := commonenum.SchedulerDelayedTaskExecuteSubject
	scheduleReq := &contractevent.DelayedTaskScheduleReq{
		Record:  created.Row,
		Subject: fmt.Sprintf("%s.%d", schedulePrefix, created.Row.ID),
		Target:  executeSubject,
	}
	if created.Row.ScheduledAt.After(time.Now()) && created.Row.TriggerType == schedulerenum.TaskTriggerTypeSchedule {
		err = u.scheduleRepo.Schedule(context.WithoutCancel(ctx), scheduleReq)
	} else {
		err = u.scheduleRepo.Publish(context.WithoutCancel(ctx), scheduleReq)
	}
	if err != nil {
		u.logger.WarnContext(
			ctx,
			"同步延迟任务 NATS 调度失败，后续由启动补偿修复",
			"error",
			err,
			"execution_record_id",
			created.Row.ID,
		)
	}
	return created.Row, nil
}
func (u *DelayedTaskUsecase) Trigger(ctx context.Context, req *DelayedTaskScheduleReq) (*model.DelayedTaskExecutionRecord, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	req.ScheduledAt = time.Now().Truncate(time.Second)
	req.TriggerType = schedulerenum.TaskTriggerTypeManual
	return u.Schedule(ctx, req)
}

type DelayedTaskCancelExecutionReq struct {
	ID             int64
	IdempotencyKey string
	BusinessKey    string
	OperatorID     int64
}

func (u *DelayedTaskUsecase) CancelExecution(ctx context.Context, req *DelayedTaskCancelExecutionReq) (*model.DelayedTaskExecutionRecord, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if strings.TrimSpace(req.BusinessKey) != "" {
		rows, err := u.executionRepo.CancelByBusinessKey(ctx, req.BusinessKey, time.Now(), req.OperatorID)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
		for _, row := range rows {
			_ = u.scheduleRepo.Cancel(ctx, fmt.Sprintf("%s.%d", schedulePrefix, row.ID))
		}
		return rows[0], nil
	}
	var query contractrepository.DelayedTaskExecutionRecordGetReq
	if req.ID > 0 {
		query.ID = &req.ID
	} else {
		query.IdempotencyKey = new(strings.TrimSpace(req.IdempotencyKey))
	}
	row, err := u.executionRepo.MarkCanceled(ctx, &query, time.Now(), req.OperatorID)
	if err != nil || row == nil {
		return row, err
	}
	if row.Status == schedulerenum.TaskExecutionStatusCanceled {
		schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
		_ = u.scheduleRepo.Cancel(ctx, fmt.Sprintf("%s.%d", schedulePrefix, row.ID))
	}
	u.runningMu.Lock()
	cancel := u.runningCancel[row.ID]
	u.runningMu.Unlock()
	if cancel != nil {
		cancel()
	}
	return row, nil
}
func (u *DelayedTaskUsecase) HandleDelayedTaskMessage(ctx context.Context, message *contractevent.DelayedTaskScheduleMessage) (*contractevent.MessageHandleResult, error) {
	if message == nil {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	record, err := u.executionRepo.Get(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{ID: &message.ExecutionRecordID})
	if err != nil {
		return nil, err
	}
	if record == nil {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	if record.Status == schedulerenum.TaskExecutionStatusSuccess ||
		record.Status == schedulerenum.TaskExecutionStatusFailed ||
		record.Status == schedulerenum.TaskExecutionStatusTimeout ||
		record.Status == schedulerenum.TaskExecutionStatusCanceled ||
		record.Status == schedulerenum.TaskExecutionStatusSkipped {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	// 延迟任务每条执行记录都是独立业务意图，只有跳过策略会因过期直接跳过。
	if record.StaleAfter != nil && record.MisfirePolicy == schedulerenum.TaskMisfirePolicySkip && time.Since(record.ScheduledAt) > *record.StaleAfter+u.clockSkewGrace {
		finishedAt := time.Now()
		_, err = u.executionRepo.MarkFinished(ctx, &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
			ID:         record.ID,
			WorkerID:   record.WorkerID,
			Attempt:    record.Attempt,
			Status:     schedulerenum.TaskExecutionStatusSkipped,
			FinishedAt: finishedAt,
			Duration:   0,
			LastError:  "scheduler delayed task message is stale",
		})
		if err != nil {
			return nil, err
		}
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	// 运行中记录未超时时延迟重投，超时后由新消费者接管或终结为超时。
	if record.Status == schedulerenum.TaskExecutionStatusRunning {
		if record.StartedAt != nil && record.StartedAt.Add(record.Timeout).After(time.Now()) {
			return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry, RetryAfter: time.Until(record.StartedAt.Add(record.Timeout))}, nil
		}
		if record.Attempt >= record.MaxAttempts {
			finishedAt := time.Now()
			duration := time.Duration(0)
			if record.StartedAt != nil {
				duration = finishedAt.Sub(*record.StartedAt)
			}
			_, err = u.executionRepo.MarkFinished(ctx, &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
				ID:         record.ID,
				WorkerID:   record.WorkerID,
				Attempt:    record.Attempt,
				Status:     schedulerenum.TaskExecutionStatusTimeout,
				FinishedAt: finishedAt,
				Duration:   duration,
				LastError:  "scheduler delayed task running lease expired",
			})
			if err != nil {
				return nil, err
			}
			return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionDiscard}, nil
		}
	}
	claim, err := u.executionRepo.Claim(ctx, &contractrepository.DelayedTaskExecutionRecordClaimReq{ID: record.ID, WorkerID: u.workerID, StartedAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if claim == nil || !claim.Claimed || claim.Row == nil {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionRetry, RetryAfter: 5 * time.Second}, nil
	}
	updated, err := u.executeDelayedRecord(ctx, claim.Row)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	// 执行失败但未达到最大次数时，返回重试结果交给 NATS 延迟重投。
	if updated.Status == schedulerenum.TaskExecutionStatusRetryPending {
		base := 5 * time.Second
		capValue := 5 * time.Minute
		factor := 1 << max(0, int(updated.Attempt)-1)
		delay := min(time.Duration(factor)*base, capValue)
		jitter, randomErr := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(delay/2)+1))
		if randomErr != nil {
			return nil, randomErr
		}
		return &contractevent.MessageHandleResult{
			Action:     schedulerenum.MessageHandleActionRetry,
			RetryAfter: delay + time.Duration(jitter.Int64()),
		}, nil
	}
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
}

func (u *DelayedTaskUsecase) executeDelayedRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*model.DelayedTaskExecutionRecord, error) {
	taskConfig, err := u.Get(ctx, &DelayedTaskGetReq{ID: record.DelayedTaskID})
	if err != nil || taskConfig == nil || !taskConfig.Enabled || taskConfig.Version != record.DelayedTaskVersion {
		finishedAt := time.Now()
		return u.executionRepo.MarkFinished(context.WithoutCancel(ctx), &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
			ID:         record.ID,
			WorkerID:   record.WorkerID,
			Attempt:    record.Attempt,
			Status:     schedulerenum.TaskExecutionStatusFailed,
			FinishedAt: finishedAt,
			Duration:   0,
			LastError:  "scheduler delayed task config is unavailable",
		})
	}
	task, ok := u.tasks[taskConfig.HandlerName.String()]
	if !ok {
		finishedAt := time.Now()
		return u.executionRepo.MarkFinished(context.WithoutCancel(ctx), &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
			ID:         record.ID,
			WorkerID:   record.WorkerID,
			Attempt:    record.Attempt,
			Status:     schedulerenum.TaskExecutionStatusFailed,
			FinishedAt: finishedAt,
			Duration:   0,
			LastError:  fmt.Sprintf("unknown delayed task handler: %s", taskConfig.HandlerName),
		})
	}
	timeout := record.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	u.runningMu.Lock()
	u.runningCancel[record.ID] = cancel
	u.runningMu.Unlock()
	defer func() {
		u.runningMu.Lock()
		delete(u.runningCancel, record.ID)
		u.runningMu.Unlock()
	}()
	startedAt := time.Now()
	result, err := task.Execute(execCtx, taskimpl.Execution{Payload: record.Payload, ScheduledAt: record.ScheduledAt})
	finishedAt := time.Now()
	duration := finishedAt.Sub(startedAt)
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
	response, markErr := u.executionRepo.MarkFinished(context.WithoutCancel(ctx), &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
		ID:         record.ID,
		WorkerID:   record.WorkerID,
		Attempt:    record.Attempt,
		Status:     statusValue,
		FinishedAt: finishedAt,
		Duration:   duration,
		LastError:  lastError,
	})
	if markErr != nil {
		return nil, markErr
	}
	if statusValue == schedulerenum.TaskExecutionStatusSuccess && result != nil {
		u.logger.InfoContext(ctx, "delayed task completed", "handler_name", taskConfig.HandlerName, constant.LogFieldExecutionID, record.ID, "result", result.Summary)
	}
	return response, nil
}

type DelayedTaskExecutionRecordPageReq struct {
	Page            *commonmodel.PageReq
	DelayedTaskID   *int64
	IdempotencyKey  *string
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

type DelayedTaskExecutionRecordPageResp struct {
	Rows []*model.DelayedTaskExecutionRecord
	Page *commonmodel.PageResp
}

func (u *DelayedTaskUsecase) PageExecutionRecords(ctx context.Context, req *DelayedTaskExecutionRecordPageReq) (*DelayedTaskExecutionRecordPageResp, error) {
	if req == nil {
		req = &DelayedTaskExecutionRecordPageReq{}
	}
	resp, err := u.executionRepo.Page(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{
		DelayedTaskID:   req.DelayedTaskID,
		IdempotencyKey:  req.IdempotencyKey,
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
	return &DelayedTaskExecutionRecordPageResp{Rows: resp.Rows, Page: resp.Page}, nil
}

func (u *DelayedTaskUsecase) EnsureSchedule(ctx context.Context) error {
	if err := u.scheduleRepo.Ensure(ctx); err != nil {
		return err
	}
	for _, status := range []schedulerenum.TaskExecutionStatus{schedulerenum.TaskExecutionStatusPending, schedulerenum.TaskExecutionStatusRetryPending} {
		rows, err := u.executionRepo.List(ctx, &contractrepository.DelayedTaskExecutionRecordGetReq{Status: new(status)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			task, err := u.Get(ctx, &DelayedTaskGetReq{ID: row.DelayedTaskID})
			if err != nil || task == nil {
				continue
			}
			schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
			executeSubject := commonenum.SchedulerDelayedTaskExecuteSubject
			req := &contractevent.DelayedTaskScheduleReq{Record: row, Subject: fmt.Sprintf("%s.%d", schedulePrefix, row.ID), Target: executeSubject}
			if row.ScheduledAt.After(time.Now()) && row.TriggerType == schedulerenum.TaskTriggerTypeSchedule {
				_ = u.scheduleRepo.Schedule(context.WithoutCancel(ctx), req)
			} else {
				_ = u.scheduleRepo.Publish(context.WithoutCancel(ctx), req)
			}
		}
	}
	return nil
}
func (u *DelayedTaskUsecase) StartConsuming(ctx context.Context) error {
	return u.scheduleRepo.Consume(ctx, u.HandleDelayedTaskMessage)
}

func (u *DelayedTaskUsecase) StopConsuming(ctx context.Context) error {
	return u.scheduleRepo.Stop(ctx)
}
