# ListDelayedTaskVersionsReq

查询指定延迟任务版本的请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**delayed_task_id** | **string** | 延迟任务 ID。 | [optional] [default to undefined]
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]

## Example

```typescript
import { ListDelayedTaskVersionsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ListDelayedTaskVersionsReq = {
    delayed_task_id,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
