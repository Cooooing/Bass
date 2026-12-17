# PageDelayedTasksResp

分页查询SchedulerDelayedTasks 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]
**rows** | [**Array&lt;DelayedTask&gt;**](DelayedTask.md) | 延迟任务配置列表。 | [optional] [default to undefined]

## Example

```typescript
import { PageDelayedTasksResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageDelayedTasksResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
