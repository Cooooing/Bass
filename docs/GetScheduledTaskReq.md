# GetScheduledTaskReq

获取SchedulerScheduled任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 定时任务 ID。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器，未传 ID 时使用。 | [optional] [default to undefined]

## Example

```typescript
import { GetScheduledTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: GetScheduledTaskReq = {
    id,
    handler_name,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
