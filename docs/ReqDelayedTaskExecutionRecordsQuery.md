# ReqDelayedTaskExecutionRecordsQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**delayed_task_id** | Option<**String**> | 延迟任务 ID。 | [optional]
**idempotency_key** | Option<**String**> | 本次延迟执行幂等键。 | [optional]
**status** | Option<**Status**> | 执行状态。 (enum: SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED, SCHEDULER_TASK_EXECUTION_STATUS_PENDING, SCHEDULER_TASK_EXECUTION_STATUS_RUNNING, SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS, SCHEDULER_TASK_EXECUTION_STATUS_FAILED, SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT, SCHEDULER_TASK_EXECUTION_STATUS_CANCELED, SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED, SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING) | [optional]
**trigger_type** | Option<**TriggerType**> | 触发类型。 (enum: SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED, SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE, SCHEDULER_TASK_TRIGGER_TYPE_MANUAL) | [optional]
**scheduled_at_range** | Option<[**models::TimeRange**](TimeRange.md)> | 计划执行时间范围。 | [optional]
**started_at_range** | Option<[**models::TimeRange**](TimeRange.md)> | 实际开始时间范围。 | [optional]
**finished_at_range** | Option<[**models::TimeRange**](TimeRange.md)> | 实际结束时间范围。 | [optional]
**duration_ms_range** | Option<[**models::Int64Range**](Int64Range.md)> | 执行耗时毫秒范围。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


