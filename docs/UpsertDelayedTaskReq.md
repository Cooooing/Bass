# UpsertDelayedTaskReq

新增或更新SchedulerDelayed任务 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 延迟任务 ID，创建时为空。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**title** | **string** | 展示标题。 | [optional] [default to undefined]
**description** | **string** | 任务说明。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用。 | [optional] [default to undefined]
**timeout_seconds** | **number** | 单次执行超时秒数。 | [optional] [default to undefined]
**max_attempts** | **number** | 最大尝试次数，0 表示使用 Scheduler 配置中的兜底值。 | [optional] [default to undefined]
**misfire_policy** | **string** | 错过计划时间后的处理策略。 | [optional] [default to undefined]
**stale_after_seconds** | **number** | 过期判断秒数；空值表示不过期。 | [optional] [default to undefined]

## Example

```typescript
import { UpsertDelayedTaskReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpsertDelayedTaskReq = {
    id,
    handler_name,
    title,
    description,
    enabled,
    timeout_seconds,
    max_attempts,
    misfire_policy,
    stale_after_seconds,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
