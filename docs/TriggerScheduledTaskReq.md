# TriggerScheduledTaskReq

TriggerSchedulerScheduled任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**payload** | **string** | 手动触发参数，空值使用默认参数。 | [optional] [default to undefined]

## Example

```typescript
import { TriggerScheduledTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: TriggerScheduledTaskReq = {
    handler_name,
    payload,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
