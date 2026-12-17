# ScheduleDelayedTaskReq

调度SchedulerDelayed任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**payload** | **string** | 本次执行参数，JSON 字符串。 | [optional] [default to undefined]
**scheduled_at** | **string** | 计划执行时间 | [optional] [default to undefined]
**idempotency_key** | **string** | 本次延迟执行幂等键 | [optional] [default to undefined]
**business_key** | **string** | 业务对象关联键，用于替换未完成执行 | [optional] [default to undefined]

## Example

```typescript
import { ScheduleDelayedTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ScheduleDelayedTaskReq = {
    handler_name,
    payload,
    scheduled_at,
    idempotency_key,
    business_key,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
