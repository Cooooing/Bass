# GetDelayedTaskReq

获取SchedulerDelayed任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 延迟任务 ID。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器，未传 ID 时使用。 | [optional] [default to undefined]

## Example

```typescript
import { GetDelayedTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: GetDelayedTaskReq = {
    id,
    handler_name,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
