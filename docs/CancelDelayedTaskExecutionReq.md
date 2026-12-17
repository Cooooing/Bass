# CancelDelayedTaskExecutionReq

取消SchedulerDelayed任务Execution 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 执行记录 ID。 | [optional] [default to undefined]
**idempotency_key** | **string** | 本次延迟执行幂等键。 | [optional] [default to undefined]
**business_key** | **string** | 业务对象关联键，取消其未完成执行。 | [optional] [default to undefined]

## Example

```typescript
import { CancelDelayedTaskExecutionReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: CancelDelayedTaskExecutionReq = {
    id,
    idempotency_key,
    business_key,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
