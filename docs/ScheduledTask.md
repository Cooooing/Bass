# ScheduledTask

Scheduled任务 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 定时任务 ID。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**title** | **string** | 展示标题。 | [optional] [default to undefined]
**description** | **string** | 任务说明。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用调度。 | [optional] [default to undefined]
**cron_spec** | **string** | cron 表达式。 | [optional] [default to undefined]
**payload** | **string** | 默认执行参数，JSON 字符串。 | [optional] [default to undefined]
**timeout_seconds** | **number** | 单次执行超时秒数。 | [optional] [default to undefined]
**allow_overlap** | **boolean** | 是否允许重叠执行。 | [optional] [default to undefined]
**max_attempts** | **number** | 最大尝试次数。 | [optional] [default to undefined]
**misfire_policy** | **string** | 错过计划时间后的处理策略。 | [optional] [default to undefined]
**stale_after_seconds** | **number** | 过期判断秒数；空值表示不过期。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]
**updated_by_id** | **string** | 最近修改操作人 ID。 | [optional] [default to undefined]
**updated_by_name** | **string** | 最近修改操作人用户名。 | [optional] [default to undefined]

## Example

```typescript
import { ScheduledTask } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ScheduledTask = {
    id,
    handler_name,
    title,
    description,
    enabled,
    cron_spec,
    payload,
    timeout_seconds,
    allow_overlap,
    max_attempts,
    misfire_policy,
    stale_after_seconds,
    created_at,
    updated_at,
    updated_by_id,
    updated_by_name,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
