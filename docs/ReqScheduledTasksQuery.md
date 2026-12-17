# ReqScheduledTasksQuery

分页查询SchedulerScheduledTasks 操作使用的 查询 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ids** | **Array&lt;string&gt;** | 定时任务 ID 列表。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**title** | **string** | 展示标题。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用调度。 | [optional] [default to undefined]

## Example

```typescript
import { ReqScheduledTasksQuery } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ReqScheduledTasksQuery = {
    ids,
    handler_name,
    title,
    enabled,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
