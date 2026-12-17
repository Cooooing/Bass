# ScheduledTaskVersion

定时任务配置历史快照。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 历史快照 ID。 | [optional] [default to undefined]
**scheduled_task_id** | **string** | 定时任务 ID。 | [optional] [default to undefined]
**version** | **string** | 配置版本号。 | [optional] [default to undefined]
**handler_name** | **string** | 代码内任务处理器快照。 | [optional] [default to undefined]
**title** | **string** | 展示标题快照。 | [optional] [default to undefined]
**description** | **string** | 任务说明快照。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用快照。 | [optional] [default to undefined]
**cron_spec** | **string** | Cron 表达式快照。 | [optional] [default to undefined]
**payload** | **string** | 默认 JSON 参数快照。 | [optional] [default to undefined]
**timeout_seconds** | **number** | 超时秒数快照。 | [optional] [default to undefined]
**stale_after_seconds** | **number** | 过期窗口秒数快照；为空表示不过期。 | [optional] [default to undefined]
**max_attempts** | **number** | 最大尝试次数快照。 | [optional] [default to undefined]
**misfire_policy** | **string** | 错过计划时间的处理策略快照。 | [optional] [default to undefined]
**allow_overlap** | **boolean** | 是否允许重叠执行快照。 | [optional] [default to undefined]
**created_at** | **string** | 快照创建时间。 | [optional] [default to undefined]
**updated_at** | **string** | 快照更新时间。 | [optional] [default to undefined]

## Example

```typescript
import { ScheduledTaskVersion } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ScheduledTaskVersion = {
    id,
    scheduled_task_id,
    version,
    handler_name,
    title,
    description,
    enabled,
    cron_spec,
    payload,
    timeout_seconds,
    stale_after_seconds,
    max_attempts,
    misfire_policy,
    allow_overlap,
    created_at,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
