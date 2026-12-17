# PageScheduledTasksResp

分页查询SchedulerScheduledTasks 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]
**rows** | [**Array&lt;ScheduledTask&gt;**](ScheduledTask.md) | 定时任务列表。 | [optional] [default to undefined]

## Example

```typescript
import { PageScheduledTasksResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageScheduledTasksResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
