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
)

type DelayedTaskUsecase struct {
	logger                  *slog.Logger
	tx                      utilent.TxFunc
	repo                    contractrepository.DelayedTaskRepo
	versionRepo             contractrepository.DelayedTaskVersionRepo
	executionRepo           contractrepository.DelayedTaskExecutionRecordRepo
	scheduleRepo            contractevent.DelayedTaskScheduleRepo
	scheduleWindow          *DelayedTaskScheduleCoordinator
	tasks                   map[string]Task
	workerPool              *commonclient.WorkerPool
	workerID                string
	runningMu               sync.Mutex
	runningCancel           map[int64]context.CancelFunc
	activeCount             int
	activeDone              chan struct{}
	stopping                bool
	clockSkewGrace          time.Duration
	delayedTaskVersionCache contractcache.DelayedTaskVersionCache
	executionPolicy         *TaskExecutionPolicy
}

func NewDelayedTaskUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	delayedTaskRepo contractrepository.DelayedTaskRepo,
	versionRepo contractrepository.DelayedTaskVersionRepo,
	executionRepo contractrepository.DelayedTaskExecutionRecordRepo,
	scheduleRepo contractevent.DelayedTaskScheduleRepo,
	scheduleWindow *DelayedTaskScheduleCoordinator,
	tasks map[string]Task,
	workerPool *commonclient.WorkerPool,
	conf *config.Bootstrap,
	delayedTaskVersionCache contractcache.DelayedTaskVersionCache,
	executionPolicy *TaskExecutionPolicy,
) *DelayedTaskUsecase {
	activeDone := make(chan struct{})
	close(activeDone)
	return &DelayedTaskUsecase{
		logger:                  logger,
		tx:                      tx,
		repo:                    delayedTaskRepo,
		versionRepo:             versionRepo,
		executionRepo:           executionRepo,
		scheduleRepo:            scheduleRepo,
		scheduleWindow:          scheduleWindow,
		tasks:                   tasks,
		workerPool:              workerPool,
		workerID:                uuid.NewString(),
		runningCancel:           make(map[int64]context.CancelFunc),
		activeDone:              activeDone,
		clockSkewGrace:          10 * time.Second,
		delayedTaskVersionCache: delayedTaskVersionCache,
		executionPolicy:         executionPolicy,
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
		maxAttempts, err := u.executionPolicy.ResolveMaxAttempts(row.MaxAttempts)
		if err != nil {
			return nil, err
		}
		row.MaxAttempts = maxAttempts
	}
	if row.MisfirePolicy == "" {
		row.MisfirePolicy = schedulerenum.TaskMisfirePolicyExecuteAll
	}
	var saved *model.DelayedTask
	var version int64
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		saved, err = u.repo.Upsert(txCtx, row)
		if err != nil {
			return err
		}
		versionRow, err := u.versionRepo.Create(txCtx, saved)
		if err == nil {
			version = versionRow.Version
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if err = u.cacheTaskVersion(ctx, saved.ID, version); err != nil && u.logger != nil {
		u.logger.WarnContext(ctx, "delayed task version cache refresh failed", "task_id", saved.ID, "error", err)
	}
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
		if existing := existingTasks[row.HandlerName]; existing != nil {
			if err = u.tx(ctx, func(txCtx context.Context) error {
				created, err := u.versionRepo.EnsureInitial(txCtx, existing)
				if err != nil || !created {
					return err
				}
				return u.executionRepo.BindLegacyVersion(txCtx, existing.ID, 1)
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

type DelayedTaskGetReq struct {
	ID          int64
	HandlerName schedulerenum.TaskHandlerName
}

func (u *DelayedTaskUsecase) Get(ctx context.Context, req *DelayedTaskGetReq) (*model.DelayedTask, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if req.HandlerName != "" {
		return u.repo.Get(ctx, &contractrepository.DelayedTaskGetReq{HandlerName: &req.HandlerName})
	}
	if req.ID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	row, err := u.repo.Get(ctx, &contractrepository.DelayedTaskGetReq{ID: &req.ID})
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

type delayedTaskSchedulePlan struct {
	HandlerName    schedulerenum.TaskHandlerName
	Payload        string
	ScheduledAt    time.Time
	IdempotencyKey string
	BusinessKey    string
	TriggerType    schedulerenum.TaskTriggerType
	OperatorID     int64
}

func (u *DelayedTaskUsecase) Schedule(ctx context.Context, req *DelayedTaskScheduleReq) (*model.DelayedTaskExecutionRecord, error) {
	return u.schedule(ctx, req)
}

func (u *DelayedTaskUsecase) ScheduleFromEvent(ctx context.Context, req *DelayedTaskScheduleReq) (*model.DelayedTaskExecutionRecord, error) {
	return u.schedule(ctx, req)
}

func (u *DelayedTaskUsecase) EnsureScheduleWindow(ctx context.Context) error {
	return u.scheduleWindow.EnsureWindow(ctx)
}

// schedule 将请求规范化、持久化执行快照，再把数据库确认后的记录登记到 JetStream。
func (u *DelayedTaskUsecase) schedule(ctx context.Context, req *DelayedTaskScheduleReq) (*model.DelayedTaskExecutionRecord, error) {
	plan, err := u.schedulePlan(req)
	if err != nil {
		return nil, err
	}
	created, canceled, err := u.persistSchedule(ctx, plan)
	if err != nil {
		return nil, err
	}
	if created == nil || created.Row == nil {
		return nil, nil
	}
	if created.Conflict && created.Row.Status != schedulerenum.TaskExecutionStatusPending {
		return created.Row, nil
	}
	if err = u.publishSchedule(ctx, created.Row, canceled); err != nil {
		return nil, err
	}
	return created.Row, nil
}

// schedulePlan 校验请求并生成不可变计划，后续事务和 NATS 操作共用这份输入。
func (*DelayedTaskUsecase) schedulePlan(req *DelayedTaskScheduleReq) (*delayedTaskSchedulePlan, error) {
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
	triggerType := req.TriggerType
	if triggerType == "" {
		triggerType = schedulerenum.TaskTriggerTypeSchedule
	}
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = uuid.NewString()
	}
	return &delayedTaskSchedulePlan{
		HandlerName: req.HandlerName, Payload: payload, ScheduledAt: req.ScheduledAt,
		IdempotencyKey: idempotencyKey, BusinessKey: strings.TrimSpace(req.BusinessKey),
		TriggerType: triggerType, OperatorID: req.OperatorID,
	}, nil
}

// persistSchedule 在同一事务读取最新任务版本、幂等创建记录并取消同业务键的旧记录。
func (u *DelayedTaskUsecase) persistSchedule(ctx context.Context, plan *delayedTaskSchedulePlan) (*contractrepository.DelayedTaskExecutionRecordCreateResp, []*model.DelayedTaskExecutionRecord, error) {
	task, err := u.Get(ctx, &DelayedTaskGetReq{HandlerName: plan.HandlerName})
	if err != nil {
		return nil, nil, err
	}
	if task == nil || !task.Enabled {
		return nil, nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var record *model.DelayedTaskExecutionRecord
	var created *contractrepository.DelayedTaskExecutionRecordCreateResp
	var canceled []*model.DelayedTaskExecutionRecord
	err = u.tx(ctx, func(txCtx context.Context) error {
		if err := u.repo.Lock(txCtx, task.ID); err != nil {
			return err
		}
		current, err := u.Get(txCtx, &DelayedTaskGetReq{ID: task.ID})
		if err != nil {
			return err
		}
		if current == nil || !current.Enabled || current.HandlerName != plan.HandlerName {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		version, err := u.versionRepo.LatestVersion(txCtx, current.ID)
		if err != nil {
			return err
		}
		record = &model.DelayedTaskExecutionRecord{
			DelayedTaskID: current.ID, DelayedTaskVersion: version,
			IdempotencyKey: plan.IdempotencyKey, BusinessKey: plan.BusinessKey,
			TriggerType: plan.TriggerType, ScheduleKey: uuid.NewString(),
			ScheduledAt: plan.ScheduledAt.Truncate(time.Second),
			Status:      schedulerenum.TaskExecutionStatusPending, Attempt: 0,
			MaxAttempts: current.MaxAttempts, Timeout: current.Timeout, StaleAfter: current.StaleAfter,
			MisfirePolicy: current.MisfirePolicy, Payload: plan.Payload, OperatorID: plan.OperatorID,
		}
		created, err = u.executionRepo.CreatePending(txCtx, record)
		if err != nil || created == nil || created.Conflict || record.BusinessKey == "" {
			return err
		}
		canceled, err = u.executionRepo.CancelByBusinessKey(txCtx, &contractrepository.DelayedTaskExecutionRecordCancelByBusinessKeyReq{
			BusinessKey: record.BusinessKey, ExceptIdempotencyKey: record.IdempotencyKey,
			FinishedAt: time.Now(), OperatorID: plan.OperatorID,
		})
		return err
	})
	return created, canceled, err
}

// publishSchedule 先尽力撤销已取消记录的 NATS schedule，再登记新记录；数据库状态仍是执行依据。
func (u *DelayedTaskUsecase) publishSchedule(ctx context.Context, record *model.DelayedTaskExecutionRecord, canceled []*model.DelayedTaskExecutionRecord) error {
	schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
	for _, row := range canceled {
		if cancelErr := u.scheduleRepo.Cancel(context.WithoutCancel(ctx), fmt.Sprintf("%s.%d", schedulePrefix, row.ID)); cancelErr != nil && u.logger != nil {
			u.logger.WarnContext(ctx, "failed to cancel replaced delayed task schedule; persisted cancellation will prevent execution", "execution_record_id", row.ID, "error", cancelErr)
		}
	}
	err := u.scheduleWindow.ScheduleRecord(context.WithoutCancel(ctx), record)
	if err != nil {
		u.logger.WarnContext(
			ctx,
			"同步延迟任务 NATS 调度失败，后续由窗口扫描补偿",
			"error",
			err,
			"execution_record_id",
			record.ID,
		)
		return err
	}
	return nil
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
		rows, err := u.executionRepo.CancelByBusinessKey(ctx, &contractrepository.DelayedTaskExecutionRecordCancelByBusinessKeyReq{
			BusinessKey: req.BusinessKey, FinishedAt: time.Now(), OperatorID: req.OperatorID,
		})
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		schedulePrefix := commonenum.SchedulerDelayedTaskScheduleSubjectPrefix
		for _, row := range rows {
			if cancelErr := u.scheduleRepo.Cancel(ctx, fmt.Sprintf("%s.%d", schedulePrefix, row.ID)); cancelErr != nil && u.logger != nil {
				u.logger.WarnContext(ctx, "failed to cancel delayed task schedule; persisted cancellation prevents execution", "execution_record_id", row.ID, "error", cancelErr)
			}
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
		if cancelErr := u.scheduleRepo.Cancel(ctx, fmt.Sprintf("%s.%d", schedulePrefix, row.ID)); cancelErr != nil && u.logger != nil {
			u.logger.WarnContext(ctx, "failed to cancel delayed task schedule; persisted cancellation prevents execution", "execution_record_id", row.ID, "error", cancelErr)
		}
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
	if record.DelayedTaskVersion != message.DelayedTaskVersion {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	if record.Status == schedulerenum.TaskExecutionStatusSuccess ||
		record.Status == schedulerenum.TaskExecutionStatusFailed ||
		record.Status == schedulerenum.TaskExecutionStatusTimeout ||
		record.Status == schedulerenum.TaskExecutionStatusCanceled ||
		record.Status == schedulerenum.TaskExecutionStatusSkipped {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	latestVersion, err := u.latestTaskVersion(ctx, record.DelayedTaskID)
	if err != nil {
		return nil, err
	}
	if record.DelayedTaskVersion != latestVersion {
		return u.skipOutdatedDelayedRecord(ctx, record)
	}
	claimRow, messageResult, err := u.claimDelayedRecord(ctx, record)
	if err != nil || messageResult != nil {
		return messageResult, err
	}
	if claimRow == nil {
		return u.executionPolicy.RetryMessage(), nil
	}
	// Claim first so the terminal update is fenced by this worker's lease.
	if claimRow.StaleAfter != nil && claimRow.MisfirePolicy == schedulerenum.TaskMisfirePolicySkip && time.Since(claimRow.ScheduledAt) > *claimRow.StaleAfter+u.clockSkewGrace {
		finishedAt := time.Now()
		finished, err := u.executionRepo.MarkFinished(ctx, &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
			ID:         claimRow.ID,
			WorkerID:   claimRow.WorkerID,
			Attempt:    claimRow.Attempt,
			Status:     schedulerenum.TaskExecutionStatusSkipped,
			FinishedAt: finishedAt,
			Duration:   0,
			LastError:  "scheduler delayed task message is stale",
		})
		if err != nil {
			return nil, err
		}
		if finished == nil || finished.Status == schedulerenum.TaskExecutionStatusRunning {
			return u.executionPolicy.RetryMessage(), nil
		}
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	updated, err := u.executeDelayedRecord(ctx, claimRow)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	// 执行失败但未达到最大次数时，返回重试结果交给 NATS 延迟重投。
	if updated.Status == schedulerenum.TaskExecutionStatusRetryPending {
		return u.executionPolicy.RetryMessage(), nil
	}
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
}

// skipOutdatedDelayedRecord 先 Claim 过期版本记录，再终结为 skipped；状态未落定时交给 NATS 重投。
func (u *DelayedTaskUsecase) skipOutdatedDelayedRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*contractevent.MessageHandleResult, error) {
	claimRow, result, err := u.claimDelayedRecord(ctx, record)
	if err != nil || result != nil {
		return result, err
	}
	if claimRow == nil {
		return u.executionPolicy.RetryMessage(), nil
	}
	finished, err := u.executionRepo.MarkFinished(ctx, &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
		ID:         claimRow.ID,
		WorkerID:   claimRow.WorkerID,
		Attempt:    claimRow.Attempt,
		Status:     schedulerenum.TaskExecutionStatusSkipped,
		FinishedAt: time.Now(),
		LastError:  "delayed task configuration version was superseded",
	})
	if err != nil {
		return nil, err
	}
	if finished == nil || finished.Status == schedulerenum.TaskExecutionStatusRunning {
		return u.executionPolicy.RetryMessage(), nil
	}
	return &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
}

// latestTaskVersion 先读缓存，未命中或出错时以版本表为准并回填缓存。
func (u *DelayedTaskUsecase) latestTaskVersion(ctx context.Context, taskID int64) (int64, error) {
	if u.delayedTaskVersionCache != nil {
		if value, found, err := u.delayedTaskVersionCache.Get(ctx, taskID); err == nil && found {
			return value, nil
		}
	}
	version, err := u.versionRepo.LatestVersion(ctx, taskID)
	if err != nil {
		return 0, err
	}
	if cacheErr := u.cacheTaskVersion(ctx, taskID, version); cacheErr != nil && u.logger != nil {
		u.logger.WarnContext(ctx, "delayed task version cache refresh failed", "task_id", taskID, "error", cacheErr)
	}
	return version, nil
}

// cacheTaskVersion 写入失败时清理可能过期的缓存值，后续读取回源数据库。
func (u *DelayedTaskUsecase) cacheTaskVersion(ctx context.Context, taskID, version int64) error {
	if u.delayedTaskVersionCache == nil || taskID <= 0 || version <= 0 {
		return nil
	}
	err := u.delayedTaskVersionCache.Set(ctx, taskID, version)
	if err != nil {
		_ = u.delayedTaskVersionCache.Delete(ctx, taskID)
	}
	return err
}

// claimDelayedRecord 只 Claim 未开始或等待重试的记录；超时中的记录先结束旧 attempt，再由 NATS 决定是否重投。
func (u *DelayedTaskUsecase) claimDelayedRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*model.DelayedTaskExecutionRecord, *contractevent.MessageHandleResult, error) {
	if record.Status == schedulerenum.TaskExecutionStatusSuccess || record.Status == schedulerenum.TaskExecutionStatusFailed ||
		record.Status == schedulerenum.TaskExecutionStatusTimeout || record.Status == schedulerenum.TaskExecutionStatusCanceled ||
		record.Status == schedulerenum.TaskExecutionStatusSkipped {
		return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	now := time.Now()
	if record.Status == schedulerenum.TaskExecutionStatusRunning {
		timeout := record.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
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
		finished, err := u.executionRepo.MarkFinished(ctx, &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
			ID: record.ID, WorkerID: record.WorkerID, Attempt: record.Attempt,
			Status: status, FinishedAt: finishedAt, Duration: finishedAt.Sub(startedAt), LastError: lastError,
		})
		if err != nil {
			return nil, nil, err
		}
		if finished == nil || finished.Status == schedulerenum.TaskExecutionStatusRunning ||
			finished.Status == schedulerenum.TaskExecutionStatusRetryPending {
			return nil, u.executionPolicy.RetryMessage(), nil
		}
		return nil, &contractevent.MessageHandleResult{Action: schedulerenum.MessageHandleActionComplete}, nil
	}
	claim, err := u.executionRepo.Claim(ctx, &contractrepository.DelayedTaskExecutionRecordClaimReq{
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

// executeDelayedRecord 将已 Claim 的记录交给 WorkerPool，并等待 handler 和终态写入完成。
func (u *DelayedTaskUsecase) executeDelayedRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*model.DelayedTaskExecutionRecord, error) {
	executionCtx, finish, err := u.beginExecution(ctx, record.ID)
	if err != nil {
		return nil, err
	}
	resultCh := make(chan delayedExecutionResult, 1)
	err = u.workerPool.Submit(func() {
		defer finish()
		timeout := record.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		runCtx, cancel := context.WithTimeout(executionCtx, timeout)
		defer cancel()
		row, runErr := u.runDelayedRecord(runCtx, record)
		resultCh <- delayedExecutionResult{row: row, err: runErr}
	})
	if err != nil {
		finish()
		return nil, err
	}
	select {
	case result := <-resultCh:
		return result.row, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type delayedExecutionResult struct {
	row *model.DelayedTaskExecutionRecord
	err error
}

// runDelayedRecord 执行业务 handler，并以 worker 与 attempt 条件落定本次执行结果。
func (u *DelayedTaskUsecase) runDelayedRecord(ctx context.Context, record *model.DelayedTaskExecutionRecord) (*model.DelayedTaskExecutionRecord, error) {
	taskVersion, err := u.versionRepo.Get(ctx, &contractrepository.DelayedTaskVersionGetReq{
		DelayedTaskID: &record.DelayedTaskID,
		Version:       &record.DelayedTaskVersion,
	})
	if err == nil && taskVersion == nil {
		err = fmt.Errorf("delayed task version %d for task %d does not exist", record.DelayedTaskVersion, record.DelayedTaskID)
	}
	handlerName := ""
	var handler Task
	if taskVersion != nil {
		handlerName = taskVersion.HandlerName.String()
		handler = u.tasks[handlerName]
	}
	if err == nil && handler == nil {
		err = fmt.Errorf("unknown delayed task handler: %s", handlerName)
	}
	executionErr := err
	startedAt := time.Now()
	if record.StartedAt != nil {
		startedAt = *record.StartedAt
	}
	var result *Result
	if executionErr == nil {
		result, executionErr = u.executeDelayedTask(ctx, handler, record)
	}
	// Leave shutdown-interrupted work recoverable. Explicit administrator cancellation has
	// already changed the row to canceled, so the conditional finish cannot overwrite it.
	ctxErr := ctx.Err()
	if errors.Is(ctxErr, context.Canceled) && executionErr != nil {
		return nil, ctx.Err()
	}
	if errors.Is(ctxErr, context.Canceled) {
		ctxErr = nil
	}
	finishedAt := time.Now()
	status, lastError := u.executionPolicy.Outcome(ctxErr, executionErr, record.Attempt, record.MaxAttempts)
	if len(lastError) > 2048 {
		lastError = lastError[:2048]
	}
	updated, err := u.executionRepo.MarkFinished(context.WithoutCancel(ctx), &contractrepository.DelayedTaskExecutionRecordMarkFinishedReq{
		ID: record.ID, WorkerID: record.WorkerID, Attempt: record.Attempt, Status: status,
		FinishedAt: finishedAt, Duration: finishedAt.Sub(startedAt), LastError: lastError,
	})
	if err == nil && status == schedulerenum.TaskExecutionStatusSuccess && result != nil && u.logger != nil {
		u.logger.InfoContext(ctx, "delayed task completed", "handler_name", handlerName, "execution_id", record.ID, "result", result.Summary)
	}
	return updated, err
}

// executeDelayedTask 把 handler panic 转为普通失败，使其走统一的 attempts 状态策略。
func (u *DelayedTaskUsecase) executeDelayedTask(ctx context.Context, handler Task, record *model.DelayedTaskExecutionRecord) (result *Result, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("delayed task handler panicked: %v", recovered)
			if u.logger != nil {
				u.logger.ErrorContext(ctx, "delayed task handler panicked", "execution_id", record.ID, "panic", recovered)
			}
		}
	}()
	return handler.Execute(ctx, Execution{Payload: record.Payload, ScheduledAt: record.ScheduledAt})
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

func (u *DelayedTaskUsecase) StartConsuming(ctx context.Context) error {
	return u.scheduleRepo.Consume(ctx, u.HandleDelayedTaskMessage)
}

func (u *DelayedTaskUsecase) StopConsuming(ctx context.Context) error {
	if err := u.scheduleRepo.Stop(ctx); err != nil {
		return err
	}
	return u.shutdownExecutions(ctx)
}

// beginExecution 登记本进程的取消句柄；数据库状态仍是跨实例的取消权威。
func (u *DelayedTaskUsecase) beginExecution(ctx context.Context, id int64) (context.Context, func(), error) {
	executionCtx, cancel := context.WithCancel(ctx)
	u.runningMu.Lock()
	if u.stopping {
		u.runningMu.Unlock()
		cancel()
		return nil, nil, fmt.Errorf("delayed task executor is stopping")
	}
	if _, exists := u.runningCancel[id]; exists {
		u.runningMu.Unlock()
		cancel()
		return nil, nil, fmt.Errorf("delayed execution %d is already running", id)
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
func (u *DelayedTaskUsecase) shutdownExecutions(ctx context.Context) error {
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
