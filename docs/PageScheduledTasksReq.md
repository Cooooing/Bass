# PageScheduledTasksReq

分页查询SchedulerScheduledTasks 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**query** | [**ReqScheduledTasksQuery**](ReqScheduledTasksQuery.md) | 查询条件。 | [optional] [default to undefined]

## Example

```typescript
import { PageScheduledTasksReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageScheduledTasksReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
