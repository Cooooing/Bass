# PageScheduledTaskExecutionRecordsReq

分页查询SchedulerScheduled任务ExecutionRecords 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**query** | [**ReqScheduledTaskExecutionRecordsQuery**](ReqScheduledTaskExecutionRecordsQuery.md) | 查询条件。 | [optional] [default to undefined]

## Example

```typescript
import { PageScheduledTaskExecutionRecordsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageScheduledTaskExecutionRecordsReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
