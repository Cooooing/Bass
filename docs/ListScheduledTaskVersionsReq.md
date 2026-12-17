# ListScheduledTaskVersionsReq

查询指定定时任务版本的请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**scheduled_task_id** | **string** | 定时任务 ID。 | [optional] [default to undefined]
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]

## Example

```typescript
import { ListScheduledTaskVersionsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ListScheduledTaskVersionsReq = {
    scheduled_task_id,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
