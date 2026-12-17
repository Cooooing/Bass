# TriggerDelayedTaskReq

TriggerSchedulerDelayed任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**payload** | **string** | 手动触发参数，空值使用空对象。 | [optional] [default to undefined]
**business_key** | **string** | 业务对象关联键；传入时会替换尚未完成的同业务执行。 | [optional] [default to undefined]

## Example

```typescript
import { TriggerDelayedTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: TriggerDelayedTaskReq = {
    handler_name,
    payload,
    business_key,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
