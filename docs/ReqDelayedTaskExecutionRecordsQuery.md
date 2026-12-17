

# ReqDelayedTaskExecutionRecordsQuery

分页查询SchedulerDelayed任务ExecutionRecords 操作使用的 查询 数据。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**delayedTaskId** | **String** | 延迟任务 ID。 |  [optional] |
|**idempotencyKey** | **String** | 本次延迟执行幂等键。 |  [optional] |
|**status** | [**StatusEnum**](#StatusEnum) | 执行状态。 |  [optional] |
|**triggerType** | [**TriggerTypeEnum**](#TriggerTypeEnum) | 触发类型。 |  [optional] |
|**scheduledAtRange** | [**TimeRange**](TimeRange.md) | 计划执行时间范围。 |  [optional] |
|**startedAtRange** | [**TimeRange**](TimeRange.md) | 实际开始时间范围。 |  [optional] |
|**finishedAtRange** | [**TimeRange**](TimeRange.md) | 实际结束时间范围。 |  [optional] |
|**durationMsRange** | [**Int64Range**](Int64Range.md) | 执行耗时毫秒范围。 |  [optional] |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_PENDING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_PENDING&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_RUNNING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_RUNNING&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS | &quot;SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_FAILED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_FAILED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT | &quot;SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_CANCELED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_CANCELED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING&quot; |



## Enum: TriggerTypeEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED | &quot;SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED&quot; |
| SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE | &quot;SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE&quot; |
| SCHEDULER_TASK_TRIGGER_TYPE_MANUAL | &quot;SCHEDULER_TASK_TRIGGER_TYPE_MANUAL&quot; |



