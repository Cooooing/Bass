# ReqScheduledTaskExecutionRecordsQuery

分页查询SchedulerScheduled任务ExecutionRecords 操作使用的 查询 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ids** | **Array&lt;string&gt;** | 执行记录 ID 列表。 | [optional] [default to undefined]
**scheduled_task_id** | **string** | 定时任务 ID。 | [optional] [default to undefined]
**status** | **string** | 执行状态。 | [optional] [default to undefined]
**trigger_type** | **string** | 触发类型。 | [optional] [default to undefined]
**scheduled_at_range** | [**TimeRange**](TimeRange.md) | 计划执行时间范围。 | [optional] [default to undefined]
**started_at_range** | [**TimeRange**](TimeRange.md) | 实际开始时间范围。 | [optional] [default to undefined]
**finished_at_range** | [**TimeRange**](TimeRange.md) | 实际结束时间范围。 | [optional] [default to undefined]
**duration_ms_range** | [**Int64Range**](Int64Range.md) | 执行耗时毫秒范围。 | [optional] [default to undefined]

## Example

```typescript
import { ReqScheduledTaskExecutionRecordsQuery } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ReqScheduledTaskExecutionRecordsQuery = {
    ids,
    scheduled_task_id,
    status,
    trigger_type,
    scheduled_at_range,
    started_at_range,
    finished_at_range,
    duration_ms_range,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
