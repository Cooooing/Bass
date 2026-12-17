# PageDelayedTaskExecutionRecordsReq

分页查询SchedulerDelayed任务ExecutionRecords 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**query** | [**ReqDelayedTaskExecutionRecordsQuery**](ReqDelayedTaskExecutionRecordsQuery.md) | 查询条件。 | [optional] [default to undefined]

## Example

```typescript
import { PageDelayedTaskExecutionRecordsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageDelayedTaskExecutionRecordsReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
